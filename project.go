package runide

import (
	"run-ide/internal/program"
)

type Project struct {
	Programs  []program.Program
	Arguments map[string]program.Argument
}
