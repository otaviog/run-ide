// Package runide loads a project definition and runs the programs it declares.
package runide

import (
	"fmt"
	"os"

	"run-ide/internal/program"
)

// EmitParseError displays to the user a message related to parsing a project.
func EmitParseError(fileRef program.FileDefinition, message string) {
	fmt.Fprintf(os.Stderr, "%v: %s\n", fileRef, message)
}

// EmitRunError displays to the user a program that failed to run, along with
// whatever it wrote to stderr before dying.
func EmitRunError(prog program.Program, err error, stderr string) {
	fmt.Fprintf(os.Stderr, "%v: program `%s` failed: %v\n", prog.Definition, prog.Name, err)
	if stderr != "" {
		fmt.Fprintln(os.Stderr, stderr)
	}
}
