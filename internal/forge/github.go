package forge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// GitHub resolves releases through the gh CLI, which owns authentication.
type GitHub struct{}

func ghPath() (string, error) {
	p, err := exec.LookPath("gh")
	if err != nil {
		return "", errors.New("gh is required for GitHub releases: install the GitHub CLI")
	}
	return p, nil
}

func (g *GitHub) Release(ctx context.Context, spec Spec) (Release, error) {
	gh, err := ghPath()
	if err != nil {
		return Release{}, err
	}
	owner, repo, err := splitOwnerRepo(spec.Host, spec.Project)
	if err != nil {
		return Release{}, err
	}
	args := []string{"release", "view"}
	if spec.Tag != "" {
		args = append(args, spec.Tag)
	}
	args = append(args, "--repo", owner+"/"+repo, "--json", "tagName,assets")
	out, err := exec.CommandContext(ctx, gh, args...).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return Release{}, fmt.Errorf("gh release view %s: %s", spec, strings.TrimSpace(string(ee.Stderr)))
		}
		return Release{}, err
	}
	var r struct {
		TagName string `json:"tagName"`
		Assets  []struct {
			Name   string `json:"name"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return Release{}, err
	}
	rel := Release{Tag: r.TagName}
	for _, a := range r.Assets {
		rel.Assets = append(rel.Assets, Asset{
			Name:   a.Name,
			SHA256: strings.TrimPrefix(a.Digest, "sha256:"),
		})
	}
	return rel, nil
}

func (g *GitHub) Download(ctx context.Context, spec Spec, asset Asset, dir string) (string, error) {
	gh, err := ghPath()
	if err != nil {
		return "", err
	}
	owner, repo, err := splitOwnerRepo(spec.Host, spec.Project)
	if err != nil {
		return "", err
	}
	args := []string{"release", "download"}
	if spec.Tag != "" {
		args = append(args, spec.Tag)
	}
	args = append(args, "--repo", owner+"/"+repo, "--pattern", asset.Name, "--dir", dir)
	out, err := exec.CommandContext(ctx, gh, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("gh release download %s: %s", spec, strings.TrimSpace(string(out)))
	}
	path := filepath.Join(dir, asset.Name)
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("gh did not download %s: %w", asset.Name, err)
	}
	return path, nil
}
