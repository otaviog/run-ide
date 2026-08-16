# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

`run-ide` is a CLI/TUI that launches executables and debuggers from target definitions in `.yml` files — the goal is VSCode `launch.json` semantics without VSCode. Selling points over launch.json: target inheritance, debugger definitions kept separate so they can be invoked from emacs/vi, and unit-test-library integration.

Status: early. `runide/inherit.go` (inheritance resolution) and `runide/os.go` (platform filtering) are the only implemented algorithms. There is no YAML/JSON parsing, no TUI, no runner, and no debugger integration yet. `runide/local_runner.go` is an empty stub. `cmd/root.go` is still `cobra-cli` scaffolding with a placeholder `--toggle` flag and no subcommands. The README describes intent, not shipped behavior.

## Module layout

The module is named `run-ide`, not a URL path — imports are `run-ide/cmd` and `run-ide/runide`. Go 1.26.5.

## Build and test

No Makefile, no CI. Plain toolchain: `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .`, `golangci-lint run ./...`. Or run `/check` to do all five.

Lint config is `.golangci.yml` (v2 schema). `revive`'s `exported` rule is suppressed while the project is pre-alpha — re-enable it once the API settles.

Single test: `go test ./runide -run TestResolveMissingBase`.

`go.mod` marks cobra/pflag/mousetrap `// indirect` even though `cmd/root.go` imports cobra directly. Run `go mod tidy` if you touch dependencies.

## Config schema

`inherit` is the canonical key name. The sample fixtures in `test/samples/proj1/` use the misspelling `inhehint`/`inhehints` — that is a typo, not the schema. Fix it rather than propagating it.

Those fixtures are hand-written design sketches, not parseable data: `run1.json` is syntactically invalid and `run1.yml` has an unclosed `${workspaceRoot` and further typos (`vibility`). Don't treat them as a spec or as test input.

Config discovery is `.run.yml` or a `.run/*.yml` directory (per the `cmd/root.go` long help). The `$HOME/.run-ide.yaml` path in the commented-out cobra scaffolding is unused — ignore it.

## Known behavior traps in `runide/inherit.go` and `runide/os.go`

- **The two resolution passes are separate and ordered.** `ResolveOS` filters by platform first, then `ResolveInheritance` flattens `inherit` chains — see `LoadProject`. `ResolveInheritance` does no OS filtering of its own.
- **`AnyOS` is the zero value of `OperatingSystem`**, so a program that omits `os` matches every platform via the `|| program.Os == AnyOS` arm in `ResolveOS`.
- **Unresolvable inheritance is not an error.** When a chain stops making progress, `ResolveInheritance` returns `(resolved, pending)`. Callers must inspect the second return value or orphaned programs vanish silently.
- **Never name a file in this package `os_linux.go`, `os_darwin.go`, or `os_windows.go`.** Those suffixes are implicit GOOS build constraints — the file would compile on one platform only. Platform-specific names live inside `os.go`.
- **`applyOverrides` intentionally does not inherit `Definition`.** It copies `derived.Definition` so the source file/line points at the derived declaration, not the base.

## Testing

`testify` is allowed for assertions. Existing tests (`runide/inherit_test.go`) use stdlib `testing` + `reflect.DeepEqual`; no need to convert them.

## Git

Conventional Commits (`feat:`, `fix:`, `chore:`), feature branch, PR to `main`.
