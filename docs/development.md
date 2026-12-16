# Development and packaging

```sh
gofmt -w cmd internal scripts
go vet ./...
go test -race ./...
go mod verify
go build ./...
go run ./scripts/package -version dev
```

Tests use local HTTP servers, fake credential stores, and temporary files. They
cover HTTP methods, paths, JSON payloads (including JSON bodies on GET),
credential precedence, keyring saves and errors, required-input help, creation
bounds, release confirmation, exact billing output, response errors,
credential redaction, redirects, cancellation, and config replacement.

The [Build workflow](../.github/workflows/build.yml) runs on branch pushes,
pull requests, and manual dispatch. It checks formatting, runs vet and race
tests, verifies modules, and builds all packages on Linux, macOS, and Windows.

## Local packaging

The [Go packaging script](../scripts/package/main.go) embeds the version with
linker flags and writes tar.gz archives for Linux/macOS and zip archives for
Windows.

## Read-only acceptance checks

In a local PowerShell terminal, save your token in the local keyring, then run
the read-only API commands:

```powershell
Set-Location path/to/autodl-cli
go run ./cmd/autodl config set-token
# Paste your developer token at the hidden prompt and press Enter.
go run ./cmd/autodl account balance
go run ./cmd/autodl instance list
go run ./cmd/autodl image list
go run ./cmd/autodl instance list --json
# If the list includes a Pro instance:
go run ./cmd/autodl instance status YOUR_INSTANCE_ID
```

Compare the read-only command results with the AutoDL console. `go run` reports
application failures as `exit status N`. The Go launcher can exit with 1 when
the CLI exits with 2. Run the compiled binary to check the CLI exit code
directly.

[Back to the README](../README.md).
