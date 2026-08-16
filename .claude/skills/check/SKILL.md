---
name: check
description: Run the full verification gate for this repo - gofmt, go vet, go build, and go test. Use after making Go changes, before committing, or when asked to verify/check the build.
---

This repo has no Makefile and no CI, so this is the verification gate.

Run all four from the repo root, in order, and report every failure:

```sh
gofmt -l .
go vet ./...
go build ./...
go test ./...
golangci-lint run ./...
```

Notes:

- `gofmt -l` prints the paths of files needing formatting and exits 0 either way — treat any output as a failure, and fix it with `gofmt -w <file>`.
- `golangci-lint` is configured by `.golangci.yml` (v2 schema, `standard` set plus errorlint/misspell/revive). If it isn't installed: `brew install golangci-lint`. It cannot analyze a package that doesn't compile, so run it after `go build`.
- If `go build ./...` fails but `go test ./runide` passes, the breakage is outside the `runide` package (typically `main.go` or `cmd/root.go`). Say so explicitly rather than reporting a blanket failure.
- If you changed imports or `go.mod`, also run `go mod tidy` and mention if it produced a diff.

Report a one-line pass/fail per step. Do not fix anything unless asked — report first.
