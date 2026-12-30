# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

`run-ide` is a CLI/TUI that runs and debugs targets defined in `.yml` files — the goal is VSCode `launch.json` semantics without VSCode. Selling points over launch.json: target inheritance, debugging from any editor (the target does not name one), and unit-test-library integration.

Status: pre-alpha, but the flow works end to end: discovery, YAML loading, target/argument/test pickers, running, and debugging Go and C/C++ in Emacs or VSCode. The README documents the user-facing YAML; keep it in sync when the schema changes. Its first `Execution` section is still partly a sketch: `--mode` and `-- param1` do not exist.

## Module layout

The module is named `run-ide`, not a URL path — imports are `run-ide/cmd` and `run-ide/internal/...`. The root package is `runide`, imported as `runide "run-ide"`. The binary is `cmd/run-ide`. Go 1.26.5.

- `cmd/` — kong commands (`list`, `run`, `debug`; `run` is the default). `resolve_target.go` is the shared path from a target name to a program ready to launch; `argument_values.go` resolves `${arg:...}`.
- root package — project loading, variables, runners (`runner_*.go`), debug hand-off (`debug_*.go`).
- `internal/program` — `Program` and its resolution passes: OS filtering, inheritance.
- `internal/projectfile`, `internal/config` — loading one file and its includes; finding the files.
- `internal/tui` — Bubble Tea pickers. Must not import a test library's package.
- `internal/pickermemory` — the test selections remembered between runs, keyed by project file and program name.
- `internal/unittest` — the `TestCase` shared by test libraries and the picker. `internal/catch2` and `internal/gotest` are the libraries so far.

## Build and test

No Makefile. Plain toolchain: `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .`, `golangci-lint run ./...`. Or run `/check` to do all five. Install with `go install ./cmd/run-ide`.

CI runs the same five on pull requests, and also requires a change to `internal/version/version.go`. See the `ci-maintenance` skill before touching workflows.

Lint config is `.golangci.yml` (v2 schema). `revive`'s `exported` rule is suppressed while the project is pre-alpha — re-enable it once the API settles.

Single test: `go test ./internal/program -run TestResolveMissingBase`.

## Config schema

Discovery walks up from the working directory to the first one holding `.run-ide.yml` or a `.run-ide/` directory of `.yml`/`.yaml` files. Unknown keys are errors.

`inherit` is the canonical key name. The sample fixtures in `test/samples/proj1/` are hand-written design sketches with typos (`inhehints`) and invalid syntax. Don't treat them as a spec or as test input. `.run-ide/main.yaml` is this repo's own, working config.

## Architecture

- **Runners compose.** `RunnerCatch2` picks tests, then delegates to its `Next` runner: `RunLocal` for `run`, `RunnerDebug` for `debug`. `RunnerGoTest` does the same for `type: go` in `test` mode, with `RunnerGo` for `run`, and passes other Go targets through. A new test library should do the same. `RunnerFor` and `DebugRunnerFor` choose the runner from `type`.
- **Runner-specific settings go in `runner_params`, never in `Program`.** `Program` keeps them undecoded; each runner decodes them into its own struct with `RunnerParams.Decode`.
- **run-ide does not speak DAP.** The editor owns the adapter, the breakpoints and the UI. run-ide builds a `DebugConfig` and hands it over: `emacsclient --eval (run-ide-debug ...)` or a `vscode://` URI. `type: go` uses Delve, everything else LLDB.
- **The editor is a user preference** (`--with` or `RUN_IDE_DEBUGGER`), so it never appears in the YAML.

## Known behavior traps

- **The two resolution passes are separate and ordered.** `ResolveOS` filters by platform first, then `ResolveInheritance` flattens `inherit` chains — see `LoadProject`. `ResolveInheritance` does no OS filtering of its own.
- **`AnyOS` is the zero value of `OperatingSystem`**, so a program that omits `os` matches every platform.
- **`ResolveInheritance` does not return an error.** Programs with an unknown base come back as its second value. Callers must inspect it or they vanish silently.
- **Not everything is inherited.** `applyOverrides` takes `Name`, `Os`, `Definition` and `Visibility` from the derived program: private bases exist to be derived into public targets. `runner_params` merge key by key, but are dropped when `type` changes.
- **`Program.Definition` only has its `File`**, set by `projectfile.LoadYaml`. `Line` is never filled in, so parse errors print line 0. The picker memory uses `File` as part of its key.
- **Never name a file `*_linux.go`, `*_darwin.go`, or `*_windows.go`** unless it really is platform-specific. Those suffixes are implicit GOOS build constraints.
- **Each URI in `debug_vscode.go` is escaped differently on purpose.** The lldb-dap extension decodes twice and ignores `args` and `initCommands` inside `config`. Go sessions go through CodeLLDB's handler, which is undocumented behavior: the Go extension has none.
- **Catch2 test names must share one comma-separated argument** (`catch2.TestSpec`). As separate arguments they match nothing. Catch2 v2 also exits with the number of tests when listing, so a nonzero status there is not a failure.
- **`go run` hides the program's exit status**, which is why `RunnerGo` builds first and then runs the binary.

## Testing

`testify` is allowed for assertions. Existing tests use stdlib `testing` + `reflect.DeepEqual`; no need to convert them.

Unit tests cannot tell whether an editor accepts a launch configuration. After changing the debug hand-off, check that a real session stops at a breakpoint, in a separate Emacs daemon or VSCode profile and not in the user's own.

## Git

Conventional Commits (`feat:`, `fix:`, `chore:`), feature branch, PR to `main`.
