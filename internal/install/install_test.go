package install

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/a2way-com/relget/internal/forge"
)

func forgeSpec(host, project string) forge.Spec {
	return forge.Spec{Host: host, Project: project}
}

func TestInstallAndRemove(t *testing.T) {
	payload := makeTarGz(t, map[string]string{"tool": "#!/bin/sh\necho hi\n"})
	payloadPath := filepath.Join(t.TempDir(), "payload.tar.gz")
	if err := os.WriteFile(payloadPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	ghDir := t.TempDir()
	script := `case "$1 $2" in
  "release view")
    echo '{"tagName":"v1.0.0","assets":[{"name":"tool.tar.gz"}]}' ;;
  "release download")
    while [ $# -gt 0 ]; do
      case "$1" in
        --dir) shift; d=$1 ;;
        --pattern) shift; p=$1 ;;
      esac
      shift
    done
    cp "` + payloadPath + `" "$d/$p" ;;
esac
`
	if err := os.WriteFile(filepath.Join(ghDir, "gh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", ghDir+":"+os.Getenv("PATH"))

	s := Store{Root: t.TempDir(), Bin: t.TempDir()}
	meta, err := Install(context.Background(), s, forgeSpec("github.com", "o/r"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if meta.Tag != "v1.0.0" || meta.Asset != "tool.tar.gz" || len(meta.Links) != 1 {
		t.Fatalf("meta = %#v", meta)
	}
	has, err := s.Has(meta.Spec())
	if err != nil || !has {
		t.Fatalf("Has = %v, %v", has, err)
	}
	link := filepath.Join(s.Bin, "tool")
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("link: %v", err)
	}
	if err := s.Remove([]Meta{meta}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("link not removed: %v", err)
	}
	if has, _ := s.Has(meta.Spec()); has {
		t.Fatal("still installed")
	}
}

func TestInstallNoLink(t *testing.T) {
	payload := makeTarGz(t, map[string]string{"tool": "#!/bin/sh\n"})
	payloadPath := filepath.Join(t.TempDir(), "payload.tar.gz")
	if err := os.WriteFile(payloadPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	ghDir := t.TempDir()
	script := `case "$1 $2" in
  "release view") echo '{"tagName":"v1","assets":[{"name":"tool.tar.gz"}]}' ;;
  "release download")
    while [ $# -gt 0 ]; do
      case "$1" in --dir) shift; d=$1 ;; --pattern) shift; p=$1 ;; esac
      shift
    done
    cp "` + payloadPath + `" "$d/$p" ;;
esac
`
	if err := os.WriteFile(filepath.Join(ghDir, "gh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", ghDir+":"+os.Getenv("PATH"))
	s := Store{Root: t.TempDir(), Bin: t.TempDir()}
	meta, err := Install(context.Background(), s, forgeSpec("github.com", "o/r"), Options{NoLink: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(meta.Links) != 0 {
		t.Fatalf("links = %v", meta.Links)
	}
	if _, err := os.Stat(filepath.Join(s.TagDir(meta.Spec(), meta.Tag), "tool")); err != nil {
		t.Fatal(err)
	}
}
