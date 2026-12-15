package forge

import "testing"

func TestParseSpec(t *testing.T) {
	cases := []struct {
		in   string
		want Spec
	}{
		{"https://github.com/cli/cli.git", Spec{Host: "github.com", Project: "cli/cli"}},
		{"github.com/owner/repo", Spec{Host: "github.com", Project: "owner/repo"}},
		{"gitlab.com/group/sub/tool@v1", Spec{Host: "gitlab.com", Project: "group/sub/tool", Tag: "v1"}},
		{"codeberg.org/forgejo/forgejo", Spec{Host: "codeberg.org", Project: "forgejo/forgejo"}},
	}
	for _, c := range cases {
		got, err := ParseSpec(c.in)
		if err != nil {
			t.Errorf("ParseSpec(%q): %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseSpec(%q) = %#v, want %#v", c.in, got, c.want)
		}
	}
	for _, bad := range []string{"", "cli", "cli/cli", "github.com/owner", "owner/../repo"} {
		if _, err := ParseSpec(bad); err == nil {
			t.Errorf("ParseSpec(%q) should fail", bad)
		}
	}
}

func TestSpecHelpers(t *testing.T) {
	s := Spec{Host: "github.com", Project: "group/tool", Tag: "v1"}
	if s.Repo() != "tool" {
		t.Fatalf("Repo = %q", s.Repo())
	}
	if s.String() != "github.com/group/tool@v1" {
		t.Fatalf("String = %q", s.String())
	}
	if s.WithoutTag().Tag != "" {
		t.Fatal("WithoutTag kept the tag")
	}
}
