package runide

import (
	"runtime"
	"testing"

	"github.com/otaviog/run-ide/internal/program"
)

func TestRunLocalStatus(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}

	cases := map[string]struct {
		script string
		want   RunStatus
	}{
		"success": {"exit 0", 0},
		"failure": {"exit 3", 3},
		"killed":  {"kill -TERM $$", 128 + 15},
		// Like Ctrl-C, which reaches both processes: run-ide has to outlive
		// the child to report how it ended.
		"interrupted": {"trap 'exit 7' INT; kill -INT $PPID; kill -INT $$", 7},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := RunLocal{}.Run(program.Program{Name: "x", Path: "sh", Args: []string{"-c", c.script}})
			if err != nil {
				t.Fatalf("Expected no error, but got: %v", err)
			}
			if got != c.want {
				t.Errorf("Expected status %d, but got: %d", c.want, got)
			}
		})
	}
}
