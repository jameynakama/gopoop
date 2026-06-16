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

build VERSION="dev":
    mkdir -p bin
    go build -v -ldflags="-X 'main.Version=v{{ VERSION }}'" -o bin/gopoop ./cmd/gopoop

run *FLAGS:
    go run ./cmd/gopoop {{ FLAGS }}

lint:
    go vet ./...
