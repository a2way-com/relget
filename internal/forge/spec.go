// Package forge resolves releases from code hosting services.
package forge

import (
	"errors"
	"fmt"
	"strings"
)

// Spec identifies a project: host/project[@tag].
// The host is always required; project may contain GitLab subgroups.
type Spec struct {
	Host    string
	Project string
	Tag     string
}

// ParseSpec reads owner/repo, host/owner/repo or a repository URL.
func ParseSpec(raw string) (Spec, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return Spec{}, errors.New("empty spec")
	}
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimSuffix(s, ".git")

	parts := make([]string, 0, 6)
	for _, p := range strings.Split(s, "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 || !looksLikeHost(parts[0]) {
		return Spec{}, fmt.Errorf("spec %q needs a host, e.g. github.com/owner/repo", raw)
	}
	host := parts[0]
	parts = parts[1:]
	if len(parts) < 2 {
		return Spec{}, fmt.Errorf("spec %q needs at least owner/repo after the host", raw)
	}
	tag := ""
	last := parts[len(parts)-1]
	if i := strings.LastIndex(last, "@"); i > 0 {
		tag = last[i+1:]
		parts[len(parts)-1] = last[:i]
	}
	for _, p := range parts {
		if p == "" || p == "." || p == ".." {
			return Spec{}, fmt.Errorf("invalid project path in %q", raw)
		}
	}
	return Spec{Host: host, Project: strings.Join(parts, "/"), Tag: tag}, nil
}

func looksLikeHost(s string) bool {
	return strings.Contains(s, ".") || s == "localhost" || strings.Contains(s, ":")
}

// Repo is the last project segment, used for asset matching.
func (s Spec) Repo() string {
	parts := strings.Split(s.Project, "/")
	return parts[len(parts)-1]
}

func (s Spec) String() string {
	out := s.Host + "/" + s.Project
	if s.Tag != "" {
		out += "@" + s.Tag
	}
	return out
}

// WithoutTag drops the tag.
func (s Spec) WithoutTag() Spec {
	s.Tag = ""
	return s
}
