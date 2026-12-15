// Package cli implements the relget command line.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/a2way-com/relget/internal/forge"
	"github.com/a2way-com/relget/internal/install"
)

// Version is the released version. The release workflow sets it from the
// pushed tag:
//
//	go build -ldflags "-X github.com/a2way-com/relget/internal/cli.Version=1.2.3"
var Version = ""

// versionString prefers the linked version, then the module version that
// `go install` records, then "dev".
func versionString() string {
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" && !strings.HasPrefix(v, "v0.0.0-") {
			return v
		}
	}
	return "dev"
}

const usage = `relget - install release artifacts from code forges, with no registry.

  relget install [flags] <spec>  install a release (GitHub via gh)
  relget list [--json]          show installed releases
  relget uninstall <spec>       remove installed releases
  relget update [spec]          reinstall at the latest (or requested) tag
  relget path <spec>            print where a release is installed
  relget version                print the version
  relget completions bash|zsh|fish  print a completion script

Specs:  host/owner/repo[@tag]     (e.g. github.com/cli/cli)
Install flags: --asset <substring>, --exe <name>, --bin <dir>, --no-link
Update flags:  --dry-run
Environment:   RELGET_DATA_DIR, RELGET_BIN_DIR
`

type flags struct {
	values map[string]string
	bools  map[string]bool
}

func parseFlags(args []string, valueFlags, boolFlags []string) ([]string, flags, error) {
	f := flags{values: map[string]string{}, bools: map[string]bool{}}
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			pos = append(pos, a)
			continue
		}
		name, val, hasVal := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		switch {
		case slices.Contains(boolFlags, name):
			if hasVal {
				return nil, f, fmt.Errorf("--%s takes no value", name)
			}
			f.bools[name] = true
		case slices.Contains(valueFlags, name):
			if !hasVal {
				i++
				if i >= len(args) {
					return nil, f, fmt.Errorf("--%s needs a value", name)
				}
				val = args[i]
			}
			f.values[name] = val
		default:
			return nil, f, fmt.Errorf("unknown flag --%s", name)
		}
	}
	return pos, f, nil
}

// Run executes one relget invocation and returns the exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 0
	}
	cmd := args[0]
	switch cmd {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "relget %s\n", versionString())
		return 0
	case "completions":
		return completions(args[1:], stdout, stderr)
	case "install", "list", "ls", "uninstall", "update", "upgrade", "path":
	default:
		fmt.Fprint(stdout, usage)
		return 0
	}

	s, err := install.DefaultStore()
	if err != nil {
		fmt.Fprintf(stderr, "relget: %v\n", err)
		return 1
	}
	switch cmd {
	case "install":
		return cmdInstall(ctx, s, args[1:], stdout, stderr)
	case "list", "ls":
		return cmdList(s, args[1:], stdout, stderr)
	case "uninstall":
		return cmdUninstall(s, args[1:], stdout, stderr)
	case "update", "upgrade":
		return cmdUpdate(ctx, s, args[1:], stdout, stderr)
	case "path":
		return cmdPath(s, args[1:], stdout, stderr)
	}
	return 0
}

func cmdInstall(ctx context.Context, s install.Store, args []string, out, errOut io.Writer) int {
	pos, f, err := parseFlags(args, []string{"asset", "exe", "bin"}, []string{"no-link"})
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	if len(pos) != 1 {
		fmt.Fprintln(errOut, "relget: install takes one spec, e.g. cli/cli")
		return 1
	}
	spec, err := forge.ParseSpec(pos[0])
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	if dir := f.values["bin"]; dir != "" {
		s.Bin = dir
	}
	meta, err := install.Install(ctx, s, spec, install.Options{
		Asset:  f.values["asset"],
		Exe:    f.values["exe"],
		NoLink: f.bools["no-link"],
	})
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "installed %s (%s)\n", meta, meta.Asset)
	for _, l := range meta.Links {
		fmt.Fprintf(out, "linked %s\n", l)
	}
	return 0
}

func cmdList(s install.Store, args []string, out, errOut io.Writer) int {
	_, f, err := parseFlags(args, nil, []string{"json"})
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	metas, err := s.Installed()
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	if f.bools["json"] {
		type row struct {
			Host      string   `json:"host"`
			Project   string   `json:"project"`
			Requested string   `json:"requested,omitempty"`
			Tag       string   `json:"tag"`
			Asset     string   `json:"asset"`
			Links     []string `json:"links,omitempty"`
			Path      string   `json:"path"`
		}
		rows := make([]row, 0, len(metas))
		for _, m := range metas {
			rows = append(rows, row{
				Host: m.Host, Project: m.Project, Requested: m.Requested,
				Tag: m.Tag, Asset: m.Asset,
				Links: m.Links, Path: s.TagDir(m.Spec(), m.Tag),
			})
		}
		if err := printJSON(out, rows); err != nil {
			fmt.Fprintf(errOut, "relget: %v\n", err)
			return 1
		}
		return 0
	}
	for _, m := range metas {
		fmt.Fprintln(out, m)
	}
	return 0
}

func cmdUninstall(s install.Store, args []string, out, errOut io.Writer) int {
	pos, _, err := parseFlags(args, nil, nil)
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	if len(pos) != 1 {
		fmt.Fprintln(errOut, "relget: uninstall takes one spec, e.g. github.com/cli/cli")
		return 1
	}
	spec, err := forge.ParseSpec(pos[0])
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	metas, err := s.Find(spec)
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	if len(metas) == 0 {
		fmt.Fprintf(out, "nothing installed for %s\n", spec)
		return 0
	}
	if err := s.Remove(metas); err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	for _, m := range metas {
		fmt.Fprintf(out, "removed %s\n", m)
	}
	return 0
}

func cmdUpdate(ctx context.Context, s install.Store, args []string, out, errOut io.Writer) int {
	pos, f, err := parseFlags(args, nil, []string{"dry-run"})
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	if len(pos) > 1 {
		fmt.Fprintln(errOut, "relget: update takes at most one spec")
		return 1
	}
	var metas []install.Meta
	if len(pos) == 1 {
		spec, err := forge.ParseSpec(pos[0])
		if err != nil {
			fmt.Fprintf(errOut, "relget: %v\n", err)
			return 1
		}
		metas, err = s.Find(spec)
		if err != nil {
			fmt.Fprintf(errOut, "relget: %v\n", err)
			return 1
		}
	} else {
		metas, err = s.Installed()
		if err != nil {
			fmt.Fprintf(errOut, "relget: %v\n", err)
			return 1
		}
	}
	failed := false
	for _, m := range metas {
		if f.bools["dry-run"] {
			fmt.Fprintf(out, "would update %s\n", m)
			continue
		}
		nm, err := install.Reinstall(ctx, s, m)
		if err != nil {
			fmt.Fprintf(errOut, "relget: update %s: %v\n", m, err)
			failed = true
			continue
		}
		if nm.Tag != m.Tag {
			// Drop the previous tag's directory and its links.
			if err := s.Remove([]install.Meta{m}); err != nil {
				fmt.Fprintf(errOut, "relget: cleanup %s: %v\n", m, err)
			}
		}
		fmt.Fprintf(out, "updated %s -> %s\n", m, nm.Tag)
	}
	if failed {
		return 1
	}
	return 0
}

func cmdPath(s install.Store, args []string, out, errOut io.Writer) int {
	pos, _, err := parseFlags(args, nil, nil)
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	if len(pos) != 1 {
		fmt.Fprintln(errOut, "relget: path takes one spec, e.g. cli/cli")
		return 1
	}
	spec, err := forge.ParseSpec(pos[0])
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	metas, err := s.Find(spec)
	if err != nil {
		fmt.Fprintf(errOut, "relget: %v\n", err)
		return 1
	}
	if len(metas) == 0 {
		fmt.Fprintf(errOut, "relget: %s is not installed\n", spec)
		return 1
	}
	for _, m := range metas {
		fmt.Fprintln(out, s.TagDir(m.Spec(), m.Tag))
	}
	return 0
}

func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
