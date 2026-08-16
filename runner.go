package runide

import "run-ide/internal/program"

type RunStatus int

const RunError RunStatus = -1

type Runner interface {
	Run(program program.Program) (RunStatus, error)
}
