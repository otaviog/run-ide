package runide

import "run-ide/internal/program"

type RunnerLLDB struct{

	dapClient DapClientConfiguration
	dapServer DapServerInstance
}

func NewRunnerLLDB() RunnerLLDB, error {
	dapServer := Dap.LaunchServer()
	dapClient := Dap.DapClientConfiguration {
		port: 104
		client: Dap.EmacsClient
	}
}

func (r RunnerLLDB) Run(program program.Program) (RunStatus, error) {
	if err := checkLLDBDapExists(); err != nil {
		return RunError, err
	}
}
