package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/a2way-com/relget/internal/forge"
	"github.com/a2way-com/relget/internal/install"
)

func TestVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run(context.Background(), []string{"version"}, &out, &errOut); code != 0 {
		t.Fatalf("version = %d, %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "relget") {
		t.Fatalf("out = %q", out.String())
	}
}

func TestParseFlags(t *testing.T) {
	pos, f, err := parseFlags([]string{"cli/cli", "--asset", "linux", "--no-link"},
		[]string{"asset"}, []string{"no-link"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pos) != 1 || pos[0] != "cli/cli" || f.values["asset"] != "linux" || !f.bools["no-link"] {
		t.Fatalf("pos=%v values=%v bools=%v", pos, f.values, f.bools)
	}
	_, f, err = parseFlags([]string{"--asset=zip"}, []string{"asset"}, nil)
	if err != nil || f.values["asset"] != "zip" {
		t.Fatalf("err=%v values=%v", err, f.values)
	}
	for _, bad := range [][]string{{"--nope"}, {"--asset"}, {"--no-link=1"}} {
		if _, _, err := parseFlags(bad, []string{"asset"}, []string{"no-link"}); err == nil {
			t.Errorf("parseFlags(%v) should fail", bad)
		}
	}
}

func TestListText(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	t.Setenv("RELGET_DATA_DIR", root)
	t.Setenv("RELGET_BIN_DIR", bin)
	s := install.Store{Root: root, Bin: bin}
	spec := forge.Spec{Host: "github.com", Project: "o/r", Tag: "v1"}
	if err := s.SaveMeta(s.TagDir(spec, "v1"), install.Meta{Host: "github.com", Project: "o/r", Tag: "v1"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run(context.Background(), []string{"list"}, &out, &errOut); code != 0 {
		t.Fatalf("list = %d, %q", code, errOut.String())
	}
	if got := out.String(); got != "github.com/o/r@v1\n" {
		t.Fatalf("out = %q", got)
	}
}

func TestListJSON(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	t.Setenv("RELGET_DATA_DIR", root)
	t.Setenv("RELGET_BIN_DIR", bin)
	s := install.Store{Root: root, Bin: bin}
	spec := forge.Spec{Host: "github.com", Project: "o/r", Tag: "v1"}
	dir := s.TagDir(spec, "v1")
	if err := s.SaveMeta(dir, install.Meta{Host: "github.com", Project: "o/r", Requested: "v1", Tag: "v1", Asset: "tool.tar.gz"}); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run(context.Background(), []string{"list", "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("list = %d, %q", code, errOut.String())
	}
	var rows []struct {
		Host      string `json:"host"`
		Project   string `json:"project"`
		Requested string `json:"requested"`
		Tag       string `json:"tag"`
		Path      string `json:"path"`
	}
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Project != "o/r" || rows[0].Requested != "v1" || rows[0].Tag != "v1" || rows[0].Path != dir {
		t.Fatalf("rows = %#v", rows)
	}
}

func TestCompletions(t *testing.T) {
	for shell, want := range map[string]string{
		"bash": "_relget",
		"zsh":  "#compdef relget",
		"fish": "complete -c relget",
	} {
		var out, errOut bytes.Buffer
		if code := Run(context.Background(), []string{"completions", shell}, &out, &errOut); code != 0 {
			t.Fatalf("completions %s = %d, %q", shell, code, errOut.String())
		}
		if !strings.Contains(out.String(), want) {
			t.Fatalf("completions %s missing %q: %q", shell, want, out.String())
		}
	}
	var out, errOut bytes.Buffer
	if code := Run(context.Background(), []string{"completions", "tcsh"}, &out, &errOut); code != 1 {
		t.Fatal("unknown shell should fail")
	}
}
