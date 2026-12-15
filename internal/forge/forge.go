package forge

import (
	"context"
	"fmt"
	"strings"
)

// Asset is one downloadable file of a release.
type Asset struct {
	Name   string
	SHA256 string
}

// Release is a resolved release.
type Release struct {
	Tag    string
	Assets []Asset
}

// Forge resolves and downloads releases for one hosting service.
type Forge interface {
	Release(ctx context.Context, spec Spec) (Release, error)
	Download(ctx context.Context, spec Spec, asset Asset, dir string) (string, error)
}

// For picks the forge for a spec's host. GitHub is supported through the
// gh CLI (which owns authentication).
func For(spec Spec) (Forge, error) {
	h := strings.ToLower(spec.Host)
	if h == "github.com" || strings.Contains(h, "github") {
		return &GitHub{}, nil
	}
	return nil, fmt.Errorf("unsupported host %q: use GitHub through the gh CLI", spec.Host)
}

// splitOwnerRepo requires exactly owner/repo.
func splitOwnerRepo(host, project string) (string, string, error) {
	parts := strings.Split(project, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("%s expects owner/repo, got %q", host, project)
	}
	return parts[0], parts[1], nil
}
