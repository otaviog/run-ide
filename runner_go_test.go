package runide

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/otaviog/run-ide/internal/program"
)

var testMode = program.RunnerParams{"mode": "test"}

func writeGoModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module sample\n\ngo 1.24\n"
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

// TestRunnerGoKeepsExitStatus guards against going back to `go run`, which
// reports 1 for any failure. The cwd is outside the module on purpose.
func TestRunnerGoKeepsExitStatus(t *testing.T) {
	dir := writeGoModule(t, map[string]string{
		"main.go": "package main\n\nimport \"os\"\n\nfunc main() { os.Exit(len(os.Args)) }\n",
	})

	status, err := RunnerGo{}.Run(program.Program{
		Name: "x", Type: program.GoRunner, Path: dir, Args: []string{"a", "b"}, Cwd: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if status != 3 {
		t.Errorf("Expected exit status 3, but got: %d", status)
	}
}

func TestRunnerGoRunsSelectedTest(t *testing.T) {
	dir := writeGoModule(t, map[string]string{
		"x_test.go": "package x\n\nimport \"testing\"\n\nfunc TestGood(t *testing.T) {}\nfunc TestBad(t *testing.T) { t.Fail() }\n",
	})

	for name, want := range map[string]RunStatus{"TestGood": 0, "TestBad": 1} {
		status, err := RunnerGo{}.Run(program.Program{
			Name: "x", Type: program.GoRunner, RunnerParams: testMode, Path: dir, Args: []string{"-run", name},
		})
		if err != nil {
			t.Fatalf("Expected no error, but got: %v", err)
		}
		if status != want {
			t.Errorf("Expected status %d for %s, but got: %d", want, name, status)
		}
	}
}

func TestRunnerGoReportsPackageWithoutTests(t *testing.T) {
	dir := writeGoModule(t, map[string]string{"x.go": "package x\n"})

	_, err := RunnerGo{}.Run(program.Program{
		Name: "x", Type: program.GoRunner, RunnerParams: testMode, Path: dir,
	})
	if err == nil {
		t.Fatal("Expected an error for a package without tests, but got nil")
	}
}

func TestResolveGoProgramRejectsPattern(t *testing.T) {
	_, _, err := resolveGoProgram(program.Program{Name: "x", Path: "./..."})
	if err == nil {
		t.Fatal("Expected an error for a package pattern, but got nil")
	}
}

func TestGoTestBinaryArgs(t *testing.T) {
	got := goTestBinaryArgs([]string{"-run", "TestX", "--count=1", "-test.v", "-custom", "-args", "-v"})
	want := []string{"-test.run", "TestX", "-test.count=1", "-test.v", "-custom", "-v"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("goTestBinaryArgs() = %q, want %q", got, want)
	}
}
