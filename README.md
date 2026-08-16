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
$ run-ide target --mode lldb -- param1 ...
# run target using lldb
$ run-ide target --mode catch2
```
