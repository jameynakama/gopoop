alias t := test
alias tf := test-force
alias b := build
alias r := run

test:
    go test -v ./...

test-force:
    go test --count=1 -v ./...

test-cover TYPE:
    go test -coverprofile cover.out ./... && go tool cover -{{ TYPE }} cover.out

test-cover-html:
    go test -coverprofile cover.out ./... && go tool cover -html cover.out

test-cover-func:
    go test -coverprofile cover.out ./... && go tool cover -func cover.out

# Rebuild word lists from SCOWL (size 70, American English).
# Requires: curl, tar, make, python3, sqlite3
words:
    #!/usr/bin/env bash
    set -euo pipefail
    SCOWL_TAG=rel-2026.02.25
    TMP=$(mktemp -d)
    trap "rm -rf $TMP" EXIT
    echo "Downloading SCOWL $SCOWL_TAG..."
    curl -fsSL "https://api.github.com/repos/en-wl/wordlist/tarball/$SCOWL_TAG" \
        | tar -xz -C "$TMP" --strip-components=1
    echo "Building SCOWL database..."
    make -C "$TMP" -s
    scowl_words() {
        "$TMP/scowl" --db "$TMP/scowl.db" word-list 70 A 1 \
            | tr '[:upper:]' '[:lower:]' \
            | grep -E "^[a-z]{$1}$" \
            | sort -u
    }
    scowl_words 4 > internal/words/words4.txt
    scowl_words 5 > internal/words/words5.txt
    scowl_words 6 > internal/words/words6.txt
    echo "words4: $(wc -l < internal/words/words4.txt) words"
    echo "words5: $(wc -l < internal/words/words5.txt) words"
    echo "words6: $(wc -l < internal/words/words6.txt) words"

build:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p bin
    VERSION="v$(cat VERSION)"
    go build -v -ldflags="-X 'main.Version=${VERSION}'" -o bin/gopoop ./cmd/gopoop

# Bump the version, commit, tag, and push.  PART is major, minor, or patch.
bump PART:
    #!/usr/bin/env python3
    import subprocess, sys

    with open("VERSION") as f:
        major, minor, patch = map(int, f.read().strip().split("."))

    part = "{{ PART }}"
    if part == "major":
        major, minor, patch = major + 1, 0, 0
    elif part == "minor":
        major, minor, patch = major, minor + 1, 0
    elif part == "patch":
        major, minor, patch = major, minor, patch + 1
    else:
        print(f"unknown part '{part}' -- use major, minor, or patch", file=sys.stderr)
        sys.exit(1)

    new_ver = f"{major}.{minor}.{patch}"
    tag = f"v{new_ver}"

    with open("VERSION", "w") as f:
        f.write(new_ver + "\n")

    subprocess.run(["jj", "describe", "-m", f"bump to {tag}"], check=True)
    subprocess.run(["jj", "new"], check=True)
    subprocess.run(["jj", "tag", "set", tag, "-r", "@-"], check=True)
    subprocess.run(["jj", "git", "push", "--tag", tag], check=True)

    import urllib.request
    module = "github.com/jameynakama/gopoop"
    for path in [f"@v/{tag}.info", "@latest"]:
        urllib.request.urlopen(f"https://proxy.golang.org/{module}/{path}")
    print(f"Released {tag} -- proxy warmed")

run *FLAGS:
    go run ./cmd/gopoop {{ FLAGS }}

lint:
    go vet ./...
