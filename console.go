// Package runide loads a project definition and runs the programs it declares.
package runide

import (
	"fmt"
	"os"

	"github.com/otaviog/run-ide/internal/program"
)

// EmitParseError displays to the user a message related to parsing a project.
func EmitParseError(fileRef program.FileDefinition, message string) {
	fmt.Fprintf(os.Stderr, "%v: %s\n", fileRef, message)
}

// EmitRunError displays to the user a program that could not be launched.
func EmitRunError(prog program.Program, err error) {
	fmt.Fprintf(os.Stderr, "%v: program `%s` failed: %v\n", prog.Definition, prog.Name, err)
}
