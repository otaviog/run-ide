package program

import (
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRunnerParamsDecode(t *testing.T) {
	var prog Program
	if err := yaml.Unmarshal([]byte("runner_params: {mode: test}"), &prog); err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	var got struct {
		Mode string `yaml:"mode"`
	}
	if err := prog.RunnerParams.Decode(&got); err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if got.Mode != "test" {
		t.Errorf("Expected mode test, but got: %q", got.Mode)
	}

	if err := (RunnerParams{"mdoe": "test"}).Decode(&got); err == nil {
		t.Error("Expected an error for an unknown key, but got nil")
	}
	if err := RunnerParams(nil).Decode(&got); err != nil {
		t.Errorf("Expected missing params to be valid, but got: %v", err)
	}
}

func TestRunnerParamsInheritance(t *testing.T) {
	base := Program{Name: "base", Type: GoRunner, RunnerParams: RunnerParams{"a": 1, "b": 1}}
	resolved, _ := ResolveInheritance([]Program{
		base,
		{Name: "inherits", Inherit: "base"},
		{Name: "overrides", Inherit: "base", RunnerParams: RunnerParams{"b": 2}},
		{Name: "other-type", Inherit: "base", Type: Catch2Runner},
	})

	want := map[string]RunnerParams{
		"base":       {"a": 1, "b": 1},
		"inherits":   {"a": 1, "b": 1},
		"overrides":  {"a": 1, "b": 2},
		"other-type": nil,
	}
	for _, prog := range resolved {
		if !reflect.DeepEqual(prog.RunnerParams, want[prog.Name]) {
			t.Errorf("params of %s = %v, want %v", prog.Name, prog.RunnerParams, want[prog.Name])
		}
	}
}
