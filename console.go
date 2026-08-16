package runide

import (
	"fmt"

	"run-ide/internal/program"
)

// Displays to the user a message related to parseing a project
func EmitParseError(fileRef program.FileDefinition, message string) {
	fmt.Printf("%v: %s", fileRef, message)
}
