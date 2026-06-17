# GoReleaser + GitHub Releases Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish cross-compiled binaries to GitHub Releases and update a Homebrew tap automatically on every `just bump` tag push.

**Architecture:** A `.goreleaser.yaml` config at repo root drives cross-compilation and publishing; a GHA workflow fires on `v*` tag pushes and runs GoReleaser; a separate `homebrew-tap` repo receives the auto-generated Formula.

**Tech Stack:** GoReleaser v2, GitHub Actions, Homebrew

---

## File Map

| Action | Path |
|---|---|
| Create | `.goreleaser.yaml` |
| Create | `.github/workflows/release.yml` |
| Modify | `.gitignore` |

---

### Task 1: Install GoReleaser locally

- [ ] **Step 1: Install via Homebrew**

```bash
brew install goreleaser/tap/goreleaser
```

- [ ] **Step 2: Verify installation**

```bash
goreleaser --version
```

Expected: prints `goreleaser version 2.x.x` (exact minor doesn't matter).

---

### Task 2: Create `.goreleaser.yaml`

- [ ] **Step 1: Write the config**

Create `.goreleaser.yaml` at repo root:

```yaml
version: 2

before:
  hooks:
    - go mod tidy

builds:
  - main: ./cmd/gopoop
    env:
      - CGO_ENABLED=0
    goos:
      - darwin
      - linux
    goarch:
      - amd64
      - arm64
    ldflags:
      - -X main.Version={{ .Tag }}

archives:
  - format: tar.gz
    name_template: "{{ .ProjectName }}_{{ .Os }}_{{ .Arch }}"

checksum:
  name_template: checksums.txt

snapshot:
  version_template: "{{ .Tag }}-snapshot"

brews:
  - repository:
      owner: jameynakama
      name: homebrew-tap
      token: "{{ .Env.TAP_GITHUB_TOKEN }}"
    homepage: https://github.com/jameynakama/gopoop
    description: A terminal word-chain puzzle game. Start from a random word, reach the target by changing one letter at a time.
    license: MIT
    install: bin.install "gopoop"

release:
  github:
    owner: jameynakama
    name: gopoop
```

- [ ] **Step 2: Validate the config**

```bash
goreleaser check
```

Expected output ends with: `config is valid` (exit 0). Fix any reported errors before continuing.

---

### Task 3: Verify snapshot build

A snapshot build cross-compiles everything locally without publishing -- the equivalent of a dry run.

- [ ] **Step 1: Run snapshot build**

```bash
goreleaser release --snapshot --clean
```

This will take ~1 minute to cross-compile 4 targets. Expected: exits 0 and prints `release succeeded`.

- [ ] **Step 2: Inspect artifacts**

```bash
ls dist/
```

Expected output includes entries like:
```
gopoop_darwin_amd64.tar.gz
gopoop_darwin_arm64.tar.gz
gopoop_linux_amd64.tar.gz
gopoop_linux_arm64.tar.gz
checksums.txt
```

If any target is missing, check the `.goreleaser.yaml` `goos`/`goarch` matrix.

- [ ] **Step 3: Spot-check a binary**

```bash
tar -xzf dist/gopoop_darwin_arm64.tar.gz -C /tmp && file /tmp/gopoop
```

Expected: `gopoop: Mach-O 64-bit executable arm64` -- confirms the binary is the right architecture and not a corrupted archive.

---

### Task 4: Add `dist/` to `.gitignore`

GoReleaser writes all build artifacts into `dist/`. It must not be committed.

- [ ] **Step 1: Append to `.gitignore`**

Add `dist/` as a new line at the end of `.gitignore`. The file currently contains:
```
bin/
*.out
```

After edit:
```
bin/
*.out
dist/
```

---

### Task 5: Create the GHA release workflow

- [ ] **Step 1: Create the workflows directory**

```bash
mkdir -p .github/workflows
```

- [ ] **Step 2: Write the workflow**

Create `.github/workflows/release.yml`:

```yaml
name: Release

on:
  push:
    tags:
      - 'v*'

permissions:
  contents: write

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod

      - uses: goreleaser/goreleaser-action@v6
        with:
          version: latest
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          TAP_GITHUB_TOKEN: ${{ secrets.TAP_GITHUB_TOKEN }}
```

`fetch-depth: 0` is required -- GoReleaser reads the full tag history to determine the changelog and version.

---

### Task 6: Create the `homebrew-tap` repo (manual, one-time)

This step cannot be automated -- do it in the browser or with `gh`.

- [ ] **Step 1: Create the public repo**

```bash
gh repo create jameynakama/homebrew-tap --public --description "Homebrew tap for jameynakama's tools"
```

- [ ] **Step 2: Create the Formula directory**

GoReleaser will write `Formula/gopoop.rb` itself on first release, but the repo must exist and be initialised. The `gh repo create` command above creates it with a default branch -- that's enough.

- [ ] **Step 3: Verify the repo is accessible**

```bash
gh repo view jameynakama/homebrew-tap
```

Expected: shows repo details without error.

---

### Task 7: Create and register `TAP_GITHUB_TOKEN` (manual, one-time)

- [ ] **Step 1: Create a Personal Access Token (classic)**

Go to: GitHub → Settings → Developer settings → Personal access tokens → Tokens (classic) → Generate new token

- Note: `tap-push-gopoop` (or similar)
- Expiration: 1 year (or no expiration)
- Scope: check **`repo`** (full repo access -- required to push to `homebrew-tap`)

Copy the token value. You won't see it again.

- [ ] **Step 2: Add the secret to the `gopoop` repo**

```bash
gh secret set TAP_GITHUB_TOKEN --repo jameynakama/gopoop
```

Paste the token when prompted.

- [ ] **Step 3: Verify the secret exists**

```bash
gh secret list --repo jameynakama/gopoop
```

Expected: `TAP_GITHUB_TOKEN` appears in the list.

---

### Task 8: Commit and push

- [ ] **Step 1: Stage and describe the commit**

```bash
jj describe -m "Add GoReleaser config and GHA release workflow"
jj new
```

- [ ] **Step 2: Verify nothing unexpected is staged**

```bash
jj diff --git
```

Expected changes: `.goreleaser.yaml`, `.github/workflows/release.yml`, `.gitignore`.

- [ ] **Step 3: Push to main**

```bash
jj git push
```

---

### Task 9: Smoke-test with a real release

- [ ] **Step 1: Bump to next patch version**

```bash
just bump patch
```

This bumps `VERSION`, commits, pushes the tag, and warms the Go proxy. The tag push triggers the GHA workflow.

- [ ] **Step 2: Watch the workflow run**

```bash
gh run watch --repo jameynakama/gopoop
```

Expected: the `Release` workflow appears and eventually shows `✓ completed`.

- [ ] **Step 3: Verify the GitHub release**

```bash
gh release view --repo jameynakama/gopoop
```

Expected: shows the new tag with 5 assets (4 tarballs + `checksums.txt`).

- [ ] **Step 4: Verify the Homebrew tap**

```bash
gh api repos/jameynakama/homebrew-tap/contents/Formula/gopoop.rb | jq -r '.content' | base64 -d | head -20
```

Expected: Ruby formula referencing the new version's tarball URL and SHA256.

- [ ] **Step 5: Test the install (optional but satisfying)**

```bash
brew tap jameynakama/tap
brew install gopoop
gopoop --version
```

Expected: installs and prints the new version string.
