# Run/IDE

<p align="center">
    <img src="./mascot.png" width=256 alt="Run/IDE mascot"/>
    <br>
    <em>Run/IDE mascot</em>
</p>

Run/IDE launches your programs and unit tests from the terminal, and debugs them
in the editor you already use.

Define each target once in a YAML file, then pick it from a menu or call it by
name. It's like VSCode's `launch.json`, but it isn't tied to one editor:
teammates on Emacs and VSCode can share the same file. Targets can inherit from
each other, and you can pick which Go or Catch2 tests to run or debug.

## Install

Needs Go 1.26.5 or newer:

```shell
go install github.com/otaviog/run-ide/cmd/run-ide@latest
```

Or download a binary from the [releases](https://github.com/otaviog/run-ide/releases).

## Execution

```shell
$ run-ide 
# show TUI to select a target
$ run-ide target
# run target
$ run-ide target --arg video/someScene=data/c.mp4
# run target, setting one of its arguments
$ run-ide debug target --with emacs
# debug target in Emacs (or --with vscode)
$ run-ide list
# list the targets
```

## Private targets

A target with `visibility: private` is left out of the picker and of
`run-ide list`. Use it for bases. Targets that inherit from it stay public.

```yaml
programs:
  - name: private/base
    visibility: private
    cwd: ${workspaceRoot}
  - name: app
    inherit: private/base
    program: ./build/app
```

## Arguments

Values to choose at launch. The key is the name, and may contain slashes:

```yaml
arguments:
  video/someScene:
    type: file # string (default), int, file or directory
    default: [data/a.mp4, data/b.mp4]
    description: scene to process

programs:
  - name: process
    program: ${workspaceRoot}/build/process
    args: ["${arg:video/someScene}"]
```

With several defaults run-ide shows a picker, with one it uses it, and with none
it asks you to type a value. `--arg video/someScene=data/c.mp4` skips the
question. `${arg:...}` and the other variables work in `program`, `args`, `cwd`,
`runner_params` and the values of `env` and `envAppend`.

Defaults may use variables such as `${workspaceRoot}` (or its alias
`${workspaceFolder}`) and `${env:HOME}`, but not other arguments. Relative `file` and `directory` values start at the workspace root.

## Debugging

`run-ide debug` hands the target to your editor, which runs the debugger and
owns the breakpoints. Set `RUN_IDE_DEBUGGER=emacs` (or `vscode`) to avoid
passing `--with` every time.

Targets with `type: go` are debugged with Delve, all others with LLDB:

```yaml
programs:
  - name: cli
    type: go
    program: ${workspaceRoot}/cmd/run-ide
    args: [list]
    cwd: ${workspaceRoot}
    runner_params:
      mode: debug # default; or test, or exec for an already built binary
```

`program` is a single package, so `./...` is rejected. In `test` mode, `args`
takes the usual flags, such as `[-run, TestFoo, -v]`.

In `test` mode, both `run-ide run` and `run-ide debug` first ask which tests to
use. Press `/` to filter by name. Setting `-run`, `-bench`, `-fuzz` or `-list` in
`args` skips the question. Benchmarks are not listed.

To offer only some of them, set `filter` to a regular expression, as in
`go test -run`, but without the `/` for subtests:

```yaml
  - name: parser-tests
    type: go
    program: ${workspaceRoot}/internal/parser
    runner_params:
      mode: test
      filter: "^TestParse"
```

C and C++ targets need no special type. Build them with `-g`:

```yaml
  - name: app
    program: ${workspaceRoot}/build/app
    cwd: ${workspaceRoot}
```

To run LLDB commands before the program is loaded, for example to import data
formatters, set `initCommands`. It also works with `type: catch2`, and
`run-ide run` ignores it:

```yaml
  - name: app
    program: ${workspaceRoot}/build/app
    cwd: ${workspaceRoot}
    runner_params:
      initCommands:
        - command script import "${workspaceRoot}/tools/formatters.py"
```

`runner_params` are inherited, except by a target that changes `type`.

With `type: catch2`, both `run-ide run` and `run-ide debug` first ask which test
cases to use. Press `/` to filter by name or tag.

To offer only some of them, set `filter` to a Catch2 test spec. Keep the quotes:
without them YAML reads `[media]` as a list.

```yaml
  - name: media-tests
    type: catch2
    program: ${workspaceRoot}/build/tests
    runner_params:
      filter: "[media]~[slow]" # tagged media, but not slow
```

### Remembered selection

The test picker starts with the tests you chose last time for that target
already ticked, whether you ran or debugged them. Press `a` to tick all, and
again to clear. The selections are kept in `run-ide/picker-memory.yaml`, inside
`~/.config` on Linux, `~/Library/Application Support` on macOS and `%AppData%`
on Windows. Delete the file to forget them.

### Emacs

Needs dap-mode, and this in your init file:

```elisp
(require 'server)
(unless (server-running-p)
  (server-start))

(defun run-ide-debug (payload)
  "Start the dap-mode session run-ide describes in PAYLOAD, a JSON string."
  (require 'dap-lldb)
  (require 'dap-dlv-go)
  (select-frame-set-input-focus (selected-frame))
  (dap-debug (json-parse-string payload :object-type 'plist)))
```

### VSCode

Needs the `code` command and these extensions:

- C, C++, Rust: `llvm-vs-code-extensions.lldb-dap`
- Go: `golang.go` and `vadimcn.vscode-lldb` (used only to start the session)

VSCode asks for confirmation the first time an extension opens a URI.

## License

[MIT](LICENSE)
