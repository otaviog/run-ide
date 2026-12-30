package runide

import (
	"reflect"
	"testing"

	"github.com/otaviog/run-ide/internal/program"
	"github.com/otaviog/run-ide/internal/unittest"
)

// recordRunner remembers the program it was given instead of running it.
type recordRunner struct{ got *program.Program }

func (r recordRunner) Run(prog program.Program) (RunStatus, error) {
	*r.got = prog
	return 0, nil
}

// TestRunnerGoTestSkipsPicker covers the targets that must not ask anything.
// The picker needs a terminal, so opening it would fail the test.
func TestRunnerGoTestSkipsPicker(t *testing.T) {
	tests := map[string]program.Program{
		"debug mode": {Args: []string{"list"}},
		"run":        {RunnerParams: testMode, Args: []string{"-v", "-run", "TestX"}},
		"run=":       {RunnerParams: testMode, Args: []string{"--run=TestX"}},
		"test.bench": {RunnerParams: testMode, Args: []string{"--test.bench=."}},
	}
	for name, prog := range tests {
		t.Run(name, func(t *testing.T) {
			prog.Type = program.GoRunner
			prog.Path = t.TempDir()

			var got program.Program
			if _, err := (RunnerGoTest{Next: recordRunner{&got}}).Run(prog); err != nil {
				t.Fatalf("Expected no error, but got: %v", err)
			}
			if !reflect.DeepEqual(got, prog) {
				t.Errorf("Expected the program unchanged, but got: %+v", got)
			}
		})
	}
}

func TestSelectsGoTestsIgnoresOtherArgs(t *testing.T) {
	args := goTestBinaryArgs([]string{"-v", "-count=1", "-args", "-run", "x"})
	if selectsGoTests(args) {
		t.Errorf("Expected %q not to select tests", args)
	}
}

func TestListGoTests(t *testing.T) {
	dir := writeGoModule(t, map[string]string{
		"x_test.go": `package x

import (
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) { fmt.Println("setting up", os.Getenv("SAMPLE")); os.Exit(m.Run()) }
func TestB(t *testing.T) {}
func TestA(t *testing.T) {}
func FuzzC(f *testing.F) {}
func BenchmarkD(b *testing.B) {}
`,
	})

	tests := map[string][]unittest.TestCase{
		"":        {{Name: "TestB"}, {Name: "TestA"}, {Name: "FuzzC"}},
		"A$|C|D$": {{Name: "TestA"}, {Name: "FuzzC"}},
		"Missing": {},
	}
	prog := program.Program{Name: "x", Path: dir, Cwd: dir}
	for filter, want := range tests {
		got, err := listGoTests(prog, filter)
		if err != nil {
			t.Fatalf("Expected no error for %q, but got: %v", filter, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("listGoTests(%q) = %+v, want %+v", filter, got, want)
		}
	}

	if _, err := listGoTests(prog, "("); err == nil {
		t.Error("Expected an error for an invalid filter, but got nil")
	}
}

func TestGoFilterNeedsTestMode(t *testing.T) {
	_, _, err := resolveGoProgram(program.Program{
		Name: "x", Path: ".", RunnerParams: program.RunnerParams{"filter": "TestX"},
	})
	if err == nil {
		t.Fatal("Expected an error for a filter outside test mode, but got nil")
	}
}

// TestWithGoTestsRunsOnlyThose runs the selection for real: TestBad and
// TestGoodToo fail, and a pattern that is not anchored would match the latter.
func TestWithGoTestsRunsOnlyThose(t *testing.T) {
	dir := writeGoModule(t, map[string]string{
		"x_test.go": "package x\n\nimport \"testing\"\n\nfunc TestGood(t *testing.T) {}\nfunc TestFine(t *testing.T) {}\nfunc TestGoodToo(t *testing.T) { t.Fail() }\nfunc TestBad(t *testing.T) { t.Fail() }\n",
	})
	prog := program.Program{
		Name: "x", Type: program.GoRunner, RunnerParams: testMode, Path: dir, Args: []string{"positional"},
	}

	for want, names := range [][]string{{"TestGood", "TestFine"}, {"TestGood", "TestBad"}} {
		status, err := RunnerGo{}.Run(withGoTests(prog, names))
		if err != nil {
			t.Fatalf("Expected no error, but got: %v", err)
		}
		if status != RunStatus(want) {
			t.Errorf("Expected status %d for %q, but got: %d", want, names, status)
		}
	}
}
