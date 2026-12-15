package forge

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeGH(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
}

func TestGitHubRelease(t *testing.T) {
	fakeGH(t, `case "$1 $2" in
  "release view") echo '{"tagName":"v1.0.0","assets":[{"name":"tool_linux_amd64.tar.gz","digest":"sha256:abc"},{"name":"tool_sha256.txt"}]}' ;;
esac
`)
	rel, err := (&GitHub{}).Release(context.Background(), Spec{Host: "github.com", Project: "o/r"})
	if err != nil {
		t.Fatal(err)
	}
	if rel.Tag != "v1.0.0" {
		t.Fatalf("tag = %q", rel.Tag)
	}
	if len(rel.Assets) != 2 || rel.Assets[0].SHA256 != "abc" {
		t.Fatalf("assets = %#v", rel.Assets)
	}
}

func TestGitHubReleaseError(t *testing.T) {
	fakeGH(t, `echo "not logged in" >&2
exit 1
`)
	_, err := (&GitHub{}).Release(context.Background(), Spec{Host: "github.com", Project: "o/r"})
	if err == nil || !strings.Contains(err.Error(), "not logged in") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitHubDownload(t *testing.T) {
	fakeGH(t, `while [ $# -gt 0 ]; do
  case "$1" in
    --dir) shift; dir=$1 ;;
    --pattern) shift; pat=$1 ;;
  esac
  shift
done
echo payload > "$dir/$pat"
`)
	dir := t.TempDir()
	path, err := (&GitHub{}).Download(context.Background(),
		Spec{Host: "github.com", Project: "o/r"}, Asset{Name: "tool.tar.gz"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "payload\n" {
		t.Fatalf("read %q, %v", data, err)
	}
}
