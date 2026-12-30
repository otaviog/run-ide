package runide

import (
	"fmt"

	"github.com/otaviog/run-ide/internal/program"
)

// nativeParams is the `runner_params` of a target without a `type`, and the
// part of them every target debugged with LLDB shares.
type nativeParams struct {
	// InitCommands are LLDB commands to run before the program is loaded, such
	// as `command script import`. They have no effect outside a debug session.
	InitCommands []string `yaml:"initCommands"`
}

// decodeNativeParams reads the settings NewDebugConfig needs from prog, which
// is any target debugged with LLDB.
func decodeNativeParams(prog program.Program) (nativeParams, error) {
	var params nativeParams
	var err error
	if prog.Type == program.Catch2Runner {
		var catch2 catch2Params
		err = prog.RunnerParams.Decode(&catch2)
		params = catch2.nativeParams
	} else {
		err = prog.RunnerParams.Decode(&params)
	}
	if err != nil {
		return nativeParams{}, fmt.Errorf("%s: %w", prog.Name, err)
	}
	return params, nil
}
