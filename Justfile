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

# Fetch and filter word lists into internal/words/ (where //go:embed can reach them)
words:
    curl -fsSL https://raw.githubusercontent.com/lorenbrichter/Words/master/Words/en.txt \
        | tr '[:upper:]' '[:lower:]' \
        | grep -E '^[a-z]{4}$' > internal/words/words4.txt
    curl -fsSL https://raw.githubusercontent.com/lorenbrichter/Words/master/Words/en.txt \
        | tr '[:upper:]' '[:lower:]' \
        | grep -E '^[a-z]{5}$' > internal/words/words5.txt
    curl -fsSL https://raw.githubusercontent.com/lorenbrichter/Words/master/Words/en.txt \
        | tr '[:upper:]' '[:lower:]' \
        | grep -E '^[a-z]{6}$' > internal/words/words6.txt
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
