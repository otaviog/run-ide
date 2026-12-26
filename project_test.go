package runide

import (
	"errors"
	"strings"
	"testing"

	"run-ide/internal/program"
)

func sampleProject() *Project {
	return &Project{
		Programs: []program.Program{
			{Name: "app", Path: "/usr/bin/app"},
			{Name: "tests", Path: "/usr/bin/tests", Type: program.Catch2Runner},
		},
	}
}

func TestFindProgramReturnsMatch(t *testing.T) {
	found, err := sampleProject().FindProgram("tests")
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if found.Path != "/usr/bin/tests" {
		t.Errorf("Expected the tests program, but got: %+v", found)
	}
}

// TestFindProgramMissingIsSentinel checks that the failure can be recognised by
// errors.Is, no matter how many layers wrap it on the way up.
func TestFindProgramMissingIsSentinel(t *testing.T) {
	_, err := sampleProject().FindProgram("nope")
	if err == nil {
		t.Fatal("Expected an error for an unknown target, but got nil")
	}
	if !errors.Is(err, ErrTargetNotFound) {
		t.Errorf("Expected errors.Is(err, ErrTargetNotFound) to hold, but got: %v", err)
	}
}

// TestFindProgramMissingNamesTarget checks the message is useful to a user who
// typo'd a target name.
func TestFindProgramMissingNamesTarget(t *testing.T) {
	_, err := sampleProject().FindProgram("nope")
	if err == nil {
		t.Fatal("Expected an error for an unknown target, but got nil")
	}
	if !strings.Contains(err.Error(), "nope") {
		t.Errorf("Expected the message to name the missing target, but got: %v", err)
	}
}

func TestNames(t *testing.T) {
	names := sampleProject().Names()
	if len(names) != 2 || names[0] != "app" || names[1] != "tests" {
		t.Errorf("Expected [app tests], but got: %v", names)
	}
}

func TestPrivateProgramsAreHiddenButFound(t *testing.T) {
	project := &Project{Programs: []program.Program{
		{Name: "base", Visibility: program.Private},
		{Name: "app"},
	}}

	if names := project.Names(); len(names) != 1 || names[0] != "app" {
		t.Errorf("Expected [app], but got: %v", names)
	}
	if _, err := project.FindProgram("base"); err != nil {
		t.Errorf("Expected the private program to be found by name, but got: %v", err)
	}
}
