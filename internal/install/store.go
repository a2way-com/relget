package install

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/a2way-com/relget/internal/forge"
)

const metaName = "relget.json"

// Meta records one installed release.
type Meta struct {
	Host        string   `json:"host"`
	Project     string   `json:"project"`
	Requested   string   `json:"requested,omitempty"` // tag asked for; empty means latest
	Tag         string   `json:"tag"`
	Asset       string   `json:"asset"`
	AssetFilter string   `json:"asset_filter,omitempty"`
	Exe         string   `json:"exe,omitempty"`
	BinDir      string   `json:"bin_dir,omitempty"`
	NoLink      bool     `json:"no_link,omitempty"`
	Links       []string `json:"links,omitempty"`
	InstalledAt string   `json:"installed_at"`
}

// Spec is the installed identity, with the resolved tag.
func (m Meta) Spec() forge.Spec {
	return forge.Spec{Host: m.Host, Project: m.Project, Tag: m.Tag}
}

func (m Meta) String() string {
	return fmt.Sprintf("%s/%s@%s", m.Host, m.Project, m.Tag)
}

// Store is the on-disk state: installs under Root, links in Bin.
type Store struct {
	Root string
	Bin  string
}

// DefaultStore uses ~/.local/share/relget and ~/.local/bin,
// overridable with RELGET_DATA_DIR and RELGET_BIN_DIR.
func DefaultStore() (Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Store{}, err
	}
	root := os.Getenv("RELGET_DATA_DIR")
	if root == "" {
		root = filepath.Join(home, ".local", "share", "relget")
	}
	bin := os.Getenv("RELGET_BIN_DIR")
	if bin == "" {
		bin = filepath.Join(home, ".local", "bin")
	}
	return Store{Root: root, Bin: bin}, nil
}

func pathSegment(s string) string {
	return strings.NewReplacer("/", "_", `\`, "_", ":", "_", "..", "_").Replace(s)
}

// ProjectDir is the directory holding every tag of a project.
func (s Store) ProjectDir(spec forge.Spec) string {
	parts := []string{s.Root, pathSegment(spec.Host)}
	for _, p := range strings.Split(spec.Project, "/") {
		parts = append(parts, pathSegment(p))
	}
	return filepath.Join(parts...)
}

// TagDir is the directory of one installed release.
func (s Store) TagDir(spec forge.Spec, tag string) string {
	return filepath.Join(s.ProjectDir(spec), pathSegment(tag))
}

// Installed returns every recorded installation.
func (s Store) Installed() ([]Meta, error) {
	var metas []Meta
	err := filepath.WalkDir(s.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() || d.Name() != metaName {
			return nil
		}
		m, err := loadMetaFile(path)
		if err != nil {
			return err
		}
		metas = append(metas, m)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(metas, func(i, j int) bool {
		if metas[i].Host != metas[j].Host {
			return metas[i].Host < metas[j].Host
		}
		if metas[i].Project != metas[j].Project {
			return metas[i].Project < metas[j].Project
		}
		return metas[i].Tag < metas[j].Tag
	})
	return metas, nil
}

func loadMetaFile(path string) (Meta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Meta{}, err
	}
	var m Meta
	if err := json.Unmarshal(data, &m); err != nil {
		return Meta{}, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}

// Find returns installations matching a spec (all tags when it has none).
func (s Store) Find(spec forge.Spec) ([]Meta, error) {
	all, err := s.Installed()
	if err != nil {
		return nil, err
	}
	var out []Meta
	for _, m := range all {
		if m.Host != spec.Host || m.Project != spec.Project {
			continue
		}
		if spec.Tag != "" && m.Tag != spec.Tag {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

func (s Store) Has(spec forge.Spec) (bool, error) {
	metas, err := s.Find(spec)
	return len(metas) > 0, err
}

// SaveMeta writes the metadata of one installation.
func (s Store) SaveMeta(dir string, m Meta) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, metaName), append(data, '\n'), 0o644)
}

// Remove uninstalls records: links first, then directories.
func (s Store) Remove(metas []Meta) error {
	for _, m := range metas {
		dir := s.TagDir(m.Spec(), m.Tag)
		bin := s.Bin
		if m.BinDir != "" {
			bin = m.BinDir
		}
		for _, name := range m.Links {
			removeLink(bin, name, dir)
		}
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		for d := filepath.Dir(dir); d != s.Root && strings.HasPrefix(d, s.Root+string(os.PathSeparator)); d = filepath.Dir(d) {
			if err := os.Remove(d); err != nil {
				break
			}
		}
	}
	return nil
}

// Link points Bin/name at target, replacing only relget-owned symlinks.
func (s Store) Link(name, target string) error {
	if err := os.MkdirAll(s.Bin, 0o755); err != nil {
		return err
	}
	link := filepath.Join(s.Bin, name)
	if fi, err := os.Lstat(link); err == nil {
		if fi.Mode()&os.ModeSymlink == 0 {
			return fmt.Errorf("%s exists and is not a symlink", link)
		}
		old, err := os.Readlink(link)
		if err != nil {
			return err
		}
		if !filepath.IsAbs(old) {
			old = filepath.Join(s.Bin, old)
		}
		if !strings.HasPrefix(filepath.Clean(old), s.Root+string(os.PathSeparator)) {
			return fmt.Errorf("%s points outside relget's directory", link)
		}
		if err := os.Remove(link); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.Symlink(target, link)
}

func removeLink(bin, name, dir string) {
	link := filepath.Join(bin, name)
	target, err := os.Readlink(link)
	if err != nil {
		return
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(bin, target)
	}
	if strings.HasPrefix(filepath.Clean(target), filepath.Clean(dir)+string(os.PathSeparator)) {
		_ = os.Remove(link)
	}
}
