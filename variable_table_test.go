package runide

import (
	"errors"
	"testing"
)

func TestStageStringEnvironment(t *testing.T) {
	t.Setenv("RUN_IDE_TEST_VAR", "value")
	t.Setenv("RUN_IDE_TEST_EMPTY", "")
	table := NewVariableTable(noArgVariables)

	got, err := table.StageString("<${env:RUN_IDE_TEST_VAR}|${env:RUN_IDE_TEST_EMPTY}>")
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if got != "<value|>" {
		t.Errorf("Expected <value|>, but got: %q", got)
	}

	var undefined UndefinedVariableError
	if _, err := table.StageString("${env:RUN_IDE_TEST_UNSET}"); !errors.As(err, &undefined) {
		t.Errorf("Expected an UndefinedVariableError, but got: %v", err)
	}
}

func TestAddDefaultVariablesAlias(t *testing.T) {
	table := NewVariableTable(noArgVariables)
	AddDefaultVariables(&table, "/work")

	got, err := table.StageString("${workspaceRoot} ${workspaceFolder}")
	if err != nil || got != "/work /work" {
		t.Errorf("StageString() = %q, %v", got, err)
	}
}
