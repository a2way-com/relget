package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLink(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	s := Store{Root: root, Bin: bin}
	target := filepath.Join(root, "github.com", "o", "r", "v1", "tool")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := s.Link("tool", target); err != nil {
		t.Fatal(err)
	}
	if err := s.Link("tool", target); err != nil {
		t.Fatalf("replacing its own link: %v", err)
	}
	foreign := filepath.Join(t.TempDir(), "foreign")
	if err := os.WriteFile(foreign, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(bin, "tool")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(foreign, link); err != nil {
		t.Fatal(err)
	}
	if err := s.Link("tool", target); err == nil {
		t.Fatal("should refuse a foreign symlink")
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(link, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := s.Link("tool", target); err == nil {
		t.Fatal("should refuse a regular file")
	}
}

func TestInstalledAndRemove(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	s := Store{Root: root, Bin: bin}
	spec := forgeSpec("github.com", "o/r")
	tag1, tag2 := "v1", "v2"
	for _, tag := range []string{tag1, tag2} {
		dir := s.TagDir(spec, tag)
		target := filepath.Join(dir, "tool")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := s.Link("tool", target); err != nil {
			t.Fatal(err)
		}
		if err := s.SaveMeta(dir, Meta{Host: spec.Host, Project: spec.Project, Tag: tag, Links: []string{"tool"}}); err != nil {
			t.Fatal(err)
		}
	}
	metas, err := s.Find(spec)
	if err != nil || len(metas) != 2 {
		t.Fatalf("Find = %v, %v", metas, err)
	}
	if err := s.Remove(metas[:1]); err != nil {
		t.Fatal(err)
	}
	// The link is shared by both tags, so it still points at the survivor.
	if _, err := os.Lstat(filepath.Join(bin, "tool")); err != nil {
		t.Fatalf("link should remain: %v", err)
	}
	metas, _ = s.Find(spec)
	if len(metas) != 1 || metas[0].Tag != tag2 {
		t.Fatalf("remaining = %v", metas)
	}
	if err := s.Remove(metas); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(bin, "tool")); !os.IsNotExist(err) {
		t.Fatalf("link not removed: %v", err)
	}
}

func TestRemoveHonorsBinDir(t *testing.T) {
	root, bin, other := t.TempDir(), t.TempDir(), t.TempDir()
	s := Store{Root: root, Bin: bin}
	spec := forgeSpec("github.com", "o/r")
	dir := s.TagDir(spec, "v1")
	target := filepath.Join(dir, "tool")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(other, "tool")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	meta := Meta{Host: spec.Host, Project: spec.Project, Tag: "v1", BinDir: other, Links: []string{"tool"}}
	if err := s.SaveMeta(dir, meta); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove([]Meta{meta}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("link in --bin dir not removed: %v", err)
	}
}
