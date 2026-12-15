package install

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/a2way-com/relget/internal/forge"
)

// Install resolves, downloads, extracts and records one release.
func Install(ctx context.Context, s Store, spec forge.Spec, opts Options) (Meta, error) {
	f, err := forge.For(spec)
	if err != nil {
		return Meta{}, err
	}
	rel, err := f.Release(ctx, spec)
	if err != nil {
		return Meta{}, err
	}
	asset, err := Pick(rel.Assets, spec, opts)
	if err != nil {
		return Meta{}, err
	}
	if err := os.MkdirAll(s.Root, 0o755); err != nil {
		return Meta{}, err
	}
	tmp, err := os.MkdirTemp(s.Root, ".install-")
	if err != nil {
		return Meta{}, err
	}
	defer os.RemoveAll(tmp)

	archive, err := f.Download(ctx, spec, asset, tmp)
	if err != nil {
		return Meta{}, err
	}
	filesDir := filepath.Join(tmp, "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		return Meta{}, err
	}
	if _, err := Extract(archive, asset.Name, filesDir); err != nil {
		return Meta{}, err
	}
	exes, err := FindExecutables(filesDir, spec.Repo(), opts.Exe)
	if err != nil {
		return Meta{}, err
	}

	dest := s.TagDir(spec, rel.Tag)
	if err := os.RemoveAll(dest); err != nil {
		return Meta{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return Meta{}, err
	}
	if err := os.Rename(filesDir, dest); err != nil {
		return Meta{}, err
	}

	meta := Meta{
		Host:        spec.Host,
		Project:     spec.Project,
		Requested:   spec.Tag,
		Tag:         rel.Tag,
		Asset:       asset.Name,
		AssetFilter: opts.Asset,
		Exe:         opts.Exe,
		BinDir:      s.Bin,
		NoLink:      opts.NoLink,
		InstalledAt: time.Now().UTC().Format(time.RFC3339),
	}
	seen := map[string]bool{}
	for _, exe := range exes {
		relPath, err := filepath.Rel(filesDir, exe)
		if err != nil {
			return Meta{}, err
		}
		name := filepath.Base(exe)
		if seen[name] {
			continue
		}
		seen[name] = true
		if opts.NoLink {
			continue
		}
		if err := s.Link(name, filepath.Join(dest, relPath)); err != nil {
			return Meta{}, err
		}
		meta.Links = append(meta.Links, name)
	}
	if err := s.SaveMeta(dest, meta); err != nil {
		return Meta{}, err
	}
	return meta, nil
}

// Reinstall updates a recorded installation with its stored options.
func Reinstall(ctx context.Context, s Store, m Meta) (Meta, error) {
	if m.BinDir != "" {
		s.Bin = m.BinDir
	}
	spec := forge.Spec{Host: m.Host, Project: m.Project, Tag: m.Requested}
	return Install(ctx, s, spec, Options{
		Asset:  m.AssetFilter,
		Exe:    m.Exe,
		NoLink: m.NoLink,
	})
}

func looksLikeLibrary(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, ".so") || strings.HasSuffix(n, ".dylib") || strings.HasSuffix(n, ".a")
}

// FindExecutables picks the files to expose on PATH.
func FindExecutables(dir, repo, only string) ([]string, error) {
	var all, exes []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		all = append(all, path)
		if info.Mode()&0o111 != 0 && !looksLikeLibrary(path) {
			exes = append(exes, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if only != "" {
		var sel []string
		for _, f := range all {
			if filepath.Base(f) == only {
				if err := os.Chmod(f, 0o755); err != nil {
					return nil, err
				}
				sel = append(sel, f)
			}
		}
		if len(sel) == 0 {
			return nil, fmt.Errorf("no file named %q in the release asset", only)
		}
		return sel, nil
	}
	if len(exes) == 0 {
		// Zip archives often lose the executable bit: fall back to names.
		for _, f := range all {
			base := filepath.Base(f)
			if base == repo || strings.HasPrefix(base, repo+"-") || strings.HasPrefix(base, repo+"_") {
				if err := os.Chmod(f, 0o755); err != nil {
					return nil, err
				}
				exes = append(exes, f)
			}
		}
	}
	if len(exes) == 0 {
		return nil, fmt.Errorf("no executable found in the release asset")
	}
	return exes, nil
}
