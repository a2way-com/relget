// Package install picks, downloads, extracts and tracks release artifacts.
package install

import (
	"fmt"
	"runtime"
	"sort"
	"strings"

	"github.com/a2way-com/relget/internal/forge"
)

// Options tune asset selection and linking.
type Options struct {
	Asset  string // only assets whose name contains this
	Exe    string // only link this executable name
	NoLink bool   // keep files in the store, create no links
	OS     string
	Arch   string
}

var (
	osTokens = map[string][]string{
		"linux":   {"linux"},
		"darwin":  {"darwin", "macos", "osx"},
		"windows": {"windows", "win64", "win32"},
	}
	archTokens = map[string][]string{
		"amd64": {"amd64", "x86_64", "x86-64", "x64"},
		"arm64": {"arm64", "aarch64"},
		"386":   {"i386", "i686", "386"},
		"arm":   {"armv6", "armv7", "armhf"},
	}
	badAssets = []string{
		"sha256", "sha512", "checksum", ".sig", ".asc", ".pem", "sbom",
		".json", ".txt", ".md", ".deb", ".rpm", ".apk", ".msi", ".dmg",
		".pkg", "source", "src.",
	}
)

func hasAny(name string, tokens []string) bool {
	for _, t := range tokens {
		if strings.Contains(name, t) {
			return true
		}
	}
	return false
}

// Score ranks a release asset for one OS/arch. Checksums, packages and
// source archives are rejected.
func Score(name, repo, goos, goarch string) (int, bool) {
	n := strings.ToLower(name)
	for _, bad := range badAssets {
		if strings.Contains(n, bad) {
			return 0, false
		}
	}
	hasOS := hasAny(n, osTokens[goos])
	if !hasOS {
		for os, tokens := range osTokens {
			if os != goos && hasAny(n, tokens) {
				return 0, false
			}
		}
	}
	hasArch := hasAny(n, archTokens[goarch])
	if !hasArch {
		for arch, tokens := range archTokens {
			if arch != goarch && hasAny(n, tokens) {
				return 0, false
			}
		}
	}
	score := 0
	if hasOS {
		score += 10
	}
	if hasArch {
		score += 5
	}
	switch {
	case strings.HasSuffix(n, ".tar.gz"), strings.HasSuffix(n, ".tgz"):
		score += 4
	case strings.HasSuffix(n, ".zip"):
		score += 3
	case strings.HasSuffix(n, ".tar.xz"), strings.HasSuffix(n, ".txz"), strings.HasSuffix(n, ".tar.bz2"):
		score += 2
	case strings.HasSuffix(n, ".tar"):
		score++
	}
	if repo != "" && strings.Contains(n, strings.ToLower(repo)) {
		score++
	}
	return score, true
}

// Pick chooses the best asset for the current platform.
func Pick(assets []forge.Asset, spec forge.Spec, opts Options) (forge.Asset, error) {
	goos, goarch := opts.OS, opts.Arch
	if goos == "" {
		goos = runtime.GOOS
	}
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	if len(assets) == 0 {
		return forge.Asset{}, fmt.Errorf("%s: release has no assets", spec)
	}
	type candidate struct {
		asset forge.Asset
		score int
	}
	var cands []candidate
	var names []string
	for _, a := range assets {
		names = append(names, a.Name)
		if opts.Asset != "" && !strings.Contains(strings.ToLower(a.Name), strings.ToLower(opts.Asset)) {
			continue
		}
		score, ok := Score(a.Name, spec.Repo(), goos, goarch)
		if !ok {
			continue
		}
		cands = append(cands, candidate{asset: a, score: score})
	}
	if len(cands) == 0 {
		sort.Strings(names)
		return forge.Asset{}, fmt.Errorf("%s: no asset for %s/%s among: %s", spec, goos, goarch, strings.Join(names, ", "))
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].asset.Name < cands[j].asset.Name
	})
	return cands[0].asset, nil
}
