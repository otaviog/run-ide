package projectfile

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/otaviog/run-ide/internal/program"
	"github.com/otaviog/run-ide/internal/rdtesting"
)

// TestLoadProjectYaml checks that every top-level key of ProjectFile is
// decoded: programs, arguments and include.
func TestLoadProjectYaml(t *testing.T) {
	path := rdtesting.WriteTempFile(t, ".yaml", `
include:
  - runners.yml
  - extra/more.yml
arguments:
  config:
    default: [debug]
programs:
  - name: base
    program: /usr/bin/base
    args:
      - "-l"
      - "-a"
    cwd: /tmp
    env:
      FOO: "1"
    envAppend:
      PATH: /opt/bin
  - name: derived
    inherit: base
    program: /usr/bin/derived
`)

	unit, err := LoadYaml(path)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	if !reflect.DeepEqual(unit.Include, []string{"runners.yml", "extra/more.yml"}) {
		t.Errorf("Expected include to be [runners.yml extra/more.yml], but got: %v", unit.Include)
	}

	wantArguments := map[string]program.Argument{"config": {DefaultValues: []string{"debug"}}}
	if !reflect.DeepEqual(unit.Arguments, wantArguments) {
		t.Errorf("Expected arguments to be %v, but got: %v", wantArguments, unit.Arguments)
	}

	if len(unit.Programs) != 2 {
		t.Fatalf("Expected 2 programs, but got: %d", len(unit.Programs))
	}

	wantBase := program.Program{
		Name:      "base",
		Path:      "/usr/bin/base",
		Args:      []string{"-l", "-a"},
		Cwd:       "/tmp",
		Env:       map[string]string{"FOO": "1"},
		EnvAppend: map[string]string{"PATH": "/opt/bin"},

		Definition: program.FileDefinition{File: path},
	}
	if !reflect.DeepEqual(unit.Programs[0], wantBase) {
		t.Errorf("Expected programs[0] to be %+v, but got: %+v", wantBase, unit.Programs[0])
	}

	if unit.Programs[1].Inherit != "base" {
		t.Errorf("Expected programs[1].Inherit to be 'base', but got: %s", unit.Programs[1].Inherit)
	}
}

// TestLoadProjectUnitOmittedOsIsAnyOS checks that a program without an `os` key
// keeps the zero value AnyOS, which matches every platform.
func TestLoadProjectUnitOmittedOsIsAnyOS(t *testing.T) {
	path := rdtesting.WriteTempFile(t, ".yaml", `
programs:
  - name: portable
    program: /usr/bin/portable
`)

	unit, err := LoadYaml(path)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if unit.Programs[0].Os != program.AnyOS {
		t.Errorf("Expected Os to be AnyOS, but got: %d", unit.Programs[0].Os)
	}
}

// TestLoadYamlOsValues checks the OperatingSystem custom unmarshaller
// over every accepted spelling.
func TestLoadYamlOsValues(t *testing.T) {
	cases := map[string]program.OperatingSystem{
		"linux":   program.Linux,
		"windows": program.Windows,
		"macos":   program.MacOs,
	}

	for literal, want := range cases {
		t.Run(literal, func(t *testing.T) {
			path := rdtesting.WriteTempFile(t, ".yaml", `
programs:
  - name: tagged
    os: `+literal+`
    program: /usr/bin/tagged
`)

			unit, err := LoadYaml(path)
			if err != nil {
				t.Fatalf("Expected no error, but got: %v", err)
			}
			if unit.Programs[0].Os != want {
				t.Errorf("Expected Os to be %d, but got: %d", want, unit.Programs[0].Os)
			}
		})
	}
}

// TestLoadYamlUnsupportedOs checks that an unknown `os` value is
// rejected by OperatingSystem.UnmarshalYAML rather than silently ignored.
func TestLoadYamlUnsupportedOs(t *testing.T) {
	path := rdtesting.WriteTempFile(t, ".yaml", `
programs:
  - name: exotic
    os: plan9
    program: /bin/exotic
`)

	unit, err := LoadYaml(path)
	if err == nil {
		t.Fatalf("Expected an error for an unsupported os, but got unit: %+v", unit)
	}
	if unit != nil {
		t.Errorf("Expected a nil unit on error, but got: %+v", unit)
	}
}

// TestLoadYamlUnknownField checks that a key matching no struct field is
// rejected at any depth. `definition` is included because its field is tagged
// `yaml:"-"`, so the document cannot set it.
func TestLoadYamlUnknownField(t *testing.T) {
	cases := map[string]string{
		"top level":  "program: []\n",
		"program":    "programs:\n  - name: base\n    inhehint: other\n",
		"argument":   "arguments:\n  config:\n    value: debug\n",
		"definition": "programs:\n  - name: base\n    definition:\n      line: 42\n",
	}

	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			unit, err := LoadYaml(rdtesting.WriteTempFile(t, ".yaml", content))
			if err == nil {
				t.Fatalf("Expected an error for an unknown field, but got unit: %+v", unit)
			}
			if !strings.Contains(err.Error(), "not found in type") {
				t.Errorf("Expected an unknown field error, but got: %v", err)
			}
			if unit != nil {
				t.Errorf("Expected a nil unit on error, but got: %+v", unit)
			}
		})
	}
}

// TestLoadYamlEmptyFile checks that an empty document yields an empty
// unit instead of an error.
func TestLoadYamlEmptyFile(t *testing.T) {
	unit, err := LoadYaml(rdtesting.WriteTempFile(t, ".yaml", ""))
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if len(unit.Programs) != 0 || len(unit.Arguments) != 0 || len(unit.Include) != 0 {
		t.Errorf("Expected an empty unit, but got: %+v", unit)
	}
}

// TestLoadYamlMissingFile checks the os.ReadFile failure path.
func TestLoadYamlMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist.yml")

	unit, err := LoadYaml(path)
	if err == nil {
		t.Fatalf("Expected an error for a missing file, but got unit: %+v", unit)
	}
	if !os.IsNotExist(err) {
		t.Errorf("Expected a not-exist error, but got: %v", err)
	}
	if unit != nil {
		t.Errorf("Expected a nil unit on error, but got: %+v", unit)
	}
}

// TestLoadYamlMalformedYAML checks the YAML decode failure path.
func TestLoadYamlMalformedYAML(t *testing.T) {
	path := rdtesting.WriteTempFile(t, ".yaml", "programs:\n  - name: base\n   program: broken-indent\n")

	unit, err := LoadYaml(path)
	if err == nil {
		t.Fatalf("Expected an error for malformed YAML, but got unit: %+v", unit)
	}
	if unit != nil {
		t.Errorf("Expected a nil unit on error, but got: %+v", unit)
	}
}

// TestLoadYamlTypeMismatch checks that a scalar where a sequence is
// expected is reported instead of being coerced.
func TestLoadYamlTypeMismatch(t *testing.T) {
	path := rdtesting.WriteTempFile(t, ".yaml", "programs: not-a-list\n")

	unit, err := LoadYaml(path)
	if err == nil {
		t.Fatalf("Expected an error for a type mismatch, but got unit: %+v", unit)
	}
	if unit != nil {
		t.Errorf("Expected a nil unit on error, but got: %+v", unit)
	}
}
