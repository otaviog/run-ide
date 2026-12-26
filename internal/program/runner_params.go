package program

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"

	"gopkg.in/yaml.v3"
)

// RunnerParams holds the settings that only one runner understands. Program
// keeps them undecoded, so it does not need to know about any runner; each
// runner decodes them into a struct of its own.
type RunnerParams map[string]any

// Decode fills target, a pointer to a struct with yaml tags. A key the struct
// does not have is an error, so that a typo does not go unnoticed.
func (params RunnerParams) Decode(target any) error {
	data, err := yaml.Marshal(params)
	if err != nil {
		return fmt.Errorf("encode runner_params: %w", err)
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("invalid runner_params: %w", err)
	}
	return nil
}

// inheritRunnerParams merges params key by key. Parameters of a different
// runner mean nothing to the derived program, so changing type drops them.
func inheritRunnerParams(base, derived Program) RunnerParams {
	if derived.Type != LocalRunner && derived.Type != base.Type {
		return derived.RunnerParams
	}
	if derived.RunnerParams == nil {
		return base.RunnerParams
	}

	merged := make(RunnerParams, len(base.RunnerParams)+len(derived.RunnerParams))
	maps.Copy(merged, base.RunnerParams)
	maps.Copy(merged, derived.RunnerParams)
	return merged
}
