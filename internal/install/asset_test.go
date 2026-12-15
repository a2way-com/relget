package install

import (
	"testing"

	"github.com/a2way-com/relget/internal/forge"
)

func assets(names ...string) []forge.Asset {
	out := make([]forge.Asset, len(names))
	for i, n := range names {
		out[i] = forge.Asset{Name: n}
	}
	return out
}

func TestPick(t *testing.T) {
	spec := forge.Spec{Host: "github.com", Project: "o/tool"}
	cases := []struct {
		name         string
		goos, goarch string
		asset        string
		assets       []forge.Asset
		want         string
		wantErr      bool
	}{
		{
			name: "linux amd64", goos: "linux", goarch: "amd64",
			assets: assets(
				"tool_1.0_darwin_amd64.tar.gz",
				"tool_1.0_linux_amd64.tar.gz",
				"tool_1.0_linux_amd64.tar.gz.sha256",
				"tool_1.0_linux_amd64.deb",
			),
			want: "tool_1.0_linux_amd64.tar.gz",
		},
		{
			name: "darwin arm64", goos: "darwin", goarch: "arm64",
			assets: assets("tool_linux_arm64.tar.gz", "tool_darwin_arm64.tar.gz"),
			want:   "tool_darwin_arm64.tar.gz",
		},
		{
			name: "no arch in asset", goos: "linux", goarch: "amd64",
			assets: assets("tool_windows_amd64.zip", "tool_linux.tar.gz"),
			want:   "tool_linux.tar.gz",
		},
		{
			name: "wrong arch only", goos: "linux", goarch: "amd64",
			assets:  assets("tool_linux_arm64.tar.gz"),
			wantErr: true,
		},
		{
			name: "asset filter", goos: "linux", goarch: "amd64", asset: "zip",
			assets: assets("tool_linux_amd64.tar.gz", "tool_linux_amd64.zip"),
			want:   "tool_linux_amd64.zip",
		},
		{
			name: "no assets", goos: "linux", goarch: "amd64",
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Pick(c.assets, spec, Options{Asset: c.asset, OS: c.goos, Arch: c.goarch})
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %#v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Name != c.want {
				t.Fatalf("got %q, want %q", got.Name, c.want)
			}
		})
	}
}
