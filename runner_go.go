package runide

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/otaviog/run-ide/internal/program"
)

// RunnerGo builds a Go package and runs the result. It builds and executes in
// two steps, rather than using `go run`, because `go run` replaces the exit
// status of the program with 1.
type RunnerGo struct{}

func (r RunnerGo) Run(prog program.Program) (RunStatus, error) {
	prog, params, err := resolveGoProgram(prog)
	if err != nil {
		return RunError, err
	}
	if params.Mode == goModeExec {
		return RunLocal{}.Run(prog)
	}

	binary, cleanup, err := buildTempGoPackage(prog, params.Mode)
	if err != nil {
		return RunError, err
	}
	defer cleanup()

	prog.Path = binary
	return RunLocal{}.Run(prog)
}

// resolveGoProgram decodes the parameters of a Go target, makes its paths
// absolute and normalizes its arguments, so that running and debugging it agree
// on what they mean.
func resolveGoProgram(prog program.Program) (program.Program, goParams, error) {
	params := goParams{Mode: goModeDebug}
	if err := prog.RunnerParams.Decode(&params); err != nil {
		return prog, params, fmt.Errorf("%s: %w", prog.Name, err)
	}

	if params.Filter != "" && params.Mode != goModeTest {
		return prog, params, fmt.Errorf("%s: `filter` needs `mode: test`, but the mode is %s", prog.Name, params.Mode)
	}

	if prog.Path == "" {
		return prog, params, fmt.Errorf("%s does not set `program`", prog.Name)
	}
	if strings.Contains(prog.Path, "...") {
		return prog, params, fmt.Errorf("%s: `program: %s` is a package pattern, but a go target takes a single package", prog.Name, prog.Path)
	}

	if params.Mode == goModeExec {
		resolved, err := resolveNativeProgram(prog)
		return resolved, params, err
	}

	workingDir, err := filepath.Abs(prog.Cwd)
	if err != nil {
		return prog, params, fmt.Errorf("resolve cwd of %s: %w", prog.Name, err)
	}
	if !filepath.IsAbs(prog.Path) {
		prog.Path = filepath.Join(workingDir, prog.Path)
	}
	prog.Path = goPackageDir(prog.Path)

	// `go test` runs tests from their package directory, and tests rely on it
	// to find testdata, so that is the default when no cwd is given.
	if params.Mode == goModeTest {
		if prog.Cwd == "" {
			workingDir = prog.Path
		}
		prog.Args = goTestBinaryArgs(prog.Args)
	}

	prog.Cwd = workingDir
	return prog, params, nil
}

// goPackageDir returns the package directory of path, which may also name a
// file inside the package.
func goPackageDir(path string) string {
	if filepath.Ext(path) == ".go" {
		return filepath.Dir(path)
	}
	return path
}

// goTestFlags are the `go test` flags that a test binary also understands, but
// only when spelled with a `test.` prefix.
var goTestFlags = map[string]bool{
	"bench": true, "benchmem": true, "benchtime": true, "count": true,
	"cpu": true, "failfast": true, "fuzz": true, "fuzztime": true,
	"list": true, "parallel": true, "run": true, "short": true,
	"shuffle": true, "skip": true, "timeout": true, "v": true,
}

// goTestBinaryArgs rewrites `go test` flags such as -run into the form the test
// binary expects (-test.run). Everything after -args belongs to the test itself
// and is left alone.
func goTestBinaryArgs(args []string) []string {
	translated := make([]string, 0, len(args))
	for i, arg := range args {
		if arg == "-args" || arg == "--args" {
			return append(translated, args[i+1:]...)
		}

		flag := strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-")
		name, _, _ := strings.Cut(flag, "=")
		if flag != arg && goTestFlags[name] {
			arg = "-test." + flag
		}
		translated = append(translated, arg)
	}
	return translated
}

// buildTempGoPackage compiles prog into a temporary directory and returns the
// binary's path. The caller must call cleanup when done with the binary; there
// is nothing to clean up after an error.
//
// Ctrl-C reaches the child through the terminal. It does not stop run-ide until
// cleanup is called, or the directory would be left behind.
func buildTempGoPackage(prog program.Program, mode goMode) (binary string, cleanup func(), err error) {
	buildDir, err := os.MkdirTemp("", "run-ide-go-")
	if err != nil {
		return "", nil, fmt.Errorf("create build directory: %w", err)
	}

	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	cleanup = func() {
		_ = os.RemoveAll(buildDir)
		signal.Stop(interrupts)
	}

	binary, err = buildGoPackage(prog, mode, buildDir)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return binary, cleanup, nil
}

// buildGoPackage compiles prog into buildDir and returns the binary's path. The
// go command runs from the package directory so that it finds the right module
// whatever the cwd of the target is.
func buildGoPackage(prog program.Program, mode goMode, buildDir string) (string, error) {
	binary := filepath.Join(buildDir, filepath.Base(prog.Path))
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	args := []string{"build", "-o", binary, "."}
	if mode == goModeTest {
		args = []string{"test", "-c", "-o", binary, "."}
	}

	cmd := exec.Command("go", args...)
	cmd.Dir = prog.Path
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("build %s: %w", prog.Name, err)
	}

	// `go test -c` succeeds without writing anything when there are no tests.
	if _, err := os.Stat(binary); errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("%s has no test files", prog.Path)
	}
	return binary, nil
}
