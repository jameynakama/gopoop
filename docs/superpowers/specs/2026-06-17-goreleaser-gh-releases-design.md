# GoReleaser + GitHub Releases Design

**Date:** 2026-06-17
**Status:** Approved

## Goal

Publish pre-built binaries for gopoop to GitHub Releases automatically on every version tag push, and update a Homebrew tap so macOS users can `brew install gopoop`.

## Components

### 1. `.goreleaser.yaml` (repo root)

Tells GoReleaser what to build and where to publish.

- **Builds:** 4 targets -- `darwin/arm64`, `darwin/amd64`, `linux/amd64`, `linux/arm64`
- **ldflags:** `-X main.Version={{ .Tag }}` -- version comes from the git tag, consistent with `just build`
- **Archives:** each binary packaged as `gopoop_{{ .Os }}_{{ .Arch }}.tar.gz`
- **Checksum:** `checksums.txt` generated and uploaded alongside archives
- **GitHub release:** GoReleaser creates the release for the tag automatically; no manual `gh release create` needed
- **Homebrew:** `brews` stanza points at `github.com/jameynakama/homebrew-tap`, writes `Formula/gopoop.rb` using the macOS arm64 tarball SHA256

### 2. `.github/workflows/release.yml`

GHA workflow that runs GoReleaser.

- **Trigger:** `on: push: tags: ['v*']`
- **Steps:** checkout (with `fetch-depth: 0` so GoReleaser can read the full tag history) → set up Go (version from `go.mod`) → run `goreleaser release --clean`
- **Env:** `GITHUB_TOKEN` (auto-provided by GHA, used for the release) and `TAP_GITHUB_TOKEN` (repo secret, used to push to the tap repo)

### 3. `github.com/jameynakama/homebrew-tap` (new public repo)

Created once by hand. GoReleaser writes `Formula/gopoop.rb` to it on each release via the GitHub API using `TAP_GITHUB_TOKEN`.

Install UX after setup:
```
brew tap jameynakama/tap
brew install gopoop
```

## Secrets required

| Secret | Scope | Where to set |
|---|---|---|
| `GITHUB_TOKEN` | auto | provided by GHA -- no action needed |
| `TAP_GITHUB_TOKEN` | `repo` on `homebrew-tap` repo | this repo's Settings → Secrets |

## Trigger flow

`just bump patch` → writes `VERSION`, describes commit, pushes tag via `jj git push --tag` → GHA workflow fires → GoReleaser builds + uploads binaries + updates tap formula.

No changes needed to the Justfile.

## Out of scope

- Windows builds
- Signing / notarization
- `apt`/`yum` package repos
- Scoop (Windows package manager)
