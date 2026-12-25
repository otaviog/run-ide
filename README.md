# Run/IDE

Run/IDE is a command line TUI for launching executables and debuggers from definitions stored .yml. 
It's similar to VSCode launch.json, but designed to run from CLI or TUI instead of having a VSCode. 
Its also offers better flexibility to deifne execution with target inheint, having debugger launch definition separated, so we can call it from emacs or vi, and integration with unit test libraries

## Execution

```shell
$ run-ide 
# show TUI to select target and customize parameters
$ run-ide target -- param1 param2 param3
# run target with param1 ...
$ run-ide debug target --with emacs
# debug target in Emacs (or --with vscode)
$ run-ide target --mode catch2
```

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
