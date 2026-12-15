# relget

Install release artifacts from code forges, with no registry: give it a
repository, it finds the right asset for your platform, extracts it, tracks it,
and links the executables.

**Supported forges:** GitHub for now, through the `gh` CLI. Authentication is
`gh`'s job (`gh auth login`), so `relget` never handles tokens.

## Install

Every release publishes one archive per platform with stable names, so the
latest one needs no version in the URL:

```bash
os=$(uname -s | tr A-Z a-z); arch=$(uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/'); wget -O /tmp/relget.tar.gz "https://github.com/a2way-com/relget/releases/latest/download/relget-$os-$arch.tar.gz" && tar -xzf /tmp/relget.tar.gz -C /tmp && /tmp/relget install github.com/a2way-com/relget
```

`uname -s` gives `Linux`/`Darwin` and `uname -m` gives `x86_64`, `aarch64` or
`arm64`, so the asset is `relget-<os>-<arch>.tar.gz` on any machine. The
archive contains a binary named `relget`, so the installed command is
`relget` whatever the platform-suffixed download is called. The bootstrap
binary then installs the same release through relget itself.

Shell completions:

```bash
relget completions bash > ~/.local/share/bash-completion/completions/relget
relget completions zsh  > ~/.zsh/completions/_relget
relget completions fish > ~/.config/fish/completions/relget.fish
```

## Usage

```bash
relget install github.com/cli/cli            # latest release, default asset
relget install github.com/sharkdp/fd@v10.2.0 # a specific tag
relget install github.com/owner/repo --asset linux_amd64 --exe tool
relget list                           # what is installed
relget list --json
relget path github.com/cli/cli        # where it lives
relget update                         # reinstall everything at latest
relget update github.com/sharkdp/fd --dry-run
relget uninstall github.com/cli/cli      # all tags
relget uninstall github.com/cli/cli@v2.0.0 # one tag
```

Specs are `host/owner/repo[@tag]`; the host is required (no forge is the
default). `https://github.com/owner/repo` works too.

### Install flags

| Flag | Meaning |
|---|---|
| `--asset <substring>` | Only consider assets whose name contains this |
| `--exe <name>` | Only link this executable name |
| `--bin <dir>` | Where links go (default `~/.local/bin`) |
| `--no-link` | Keep files in the store, create no links |

Extra arguments are never passed to the forge; `relget` is non-interactive.

## State

```
~/.local/share/relget/<host>/<project>/<tag>/
├── <extracted files>
└── relget.json          # what was installed, from where, and its links
```

Executables are symlinked into `~/.local/bin` (or `--bin`). `relget` refuses to
replace a symlink it does not own, so it never clobbers another tool.

Overrides: `RELGET_DATA_DIR`, `RELGET_BIN_DIR`.

## How it works

1. Resolve the release with `gh release view --json tagName,assets`.
2. Score assets for the current OS/arch: platform matches win, checksums,
   `.deb`/`.rpm`/`.dmg`, and source archives are rejected, archives are preferred.
3. Download with `gh release download`.
4. Extract `.tar.gz`, `.zip`, plain files, and other tarballs through system `tar`.
5. Record metadata and link executables.

Only first-level artifacts are tracked: `relget` installs what you asked for,
not a dependency tree.

## Development

```bash
go build ./...
go test ./...
go vet ./...
```

The repository ships a devcontainer in `.devcontainer/`.

## Roadmap

- GitLab (release links + generic packages)
- Codeberg/Forgejo/Gitea (GitHub-shaped API)
- Bitbucket Cloud (downloads only)
