# ---------------------------------
# Configuration
# ---------------------------------

module := "github.com/freezingsnail/proof"
cli_name := "proof"
cli_pkg := "./cmd/" + cli_name
bin_dir := "bin"

go := "go"
git_tag := `git describe --tags --always --dirty`

default: test build

build:
    @echo "→ Building {{cli_name}}"
    mkdir -p {{bin_dir}}
    {{go}} build -ldflags "-X {{module}}/pkg.FormatVersion={{git_tag}}" -o {{bin_dir}}/{{cli_name}} {{cli_pkg}}


test:
    @echo "→ Running tests"
    {{go}} test ./...

install:
    @echo "→ Installing {{cli_name}}"
    {{go}} install {{cli_pkg}}

fmt:
    @echo "→ Formatting"
    {{go}} fmt ./...

vet:
    @echo "→ Vetting"
    {{go}} vet ./...


lint:
    @command -v golangci-lint >/dev/null 2>&1 || (echo "golangci-lint not installed" && exit 1)
    golangci-lint run ./...

clean:
    @echo "→ Cleaning"
    rm -rf {{bin_dir}}

ci: fmt vet test

