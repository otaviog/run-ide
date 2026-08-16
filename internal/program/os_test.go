package program

import "testing"

// hostOS returns the OS the test is running on, so that fixtures survive
// ResolveOS's filtering on every platform.
func hostOS(t *testing.T) OperatingSystem {
	t.Helper()
	os, err := currentOS()
	if err != nil {
		t.Fatalf("Expected no error from currentOS, but got: %v", err)
	}
	return os
}

// TestResolveOSDropsOtherOs checks that programs declared for another OS are
// dropped, and that the host's own programs survive.
func TestResolveOSDropsOtherOs(t *testing.T) {
	os := hostOS(t)
	otherOs := Linux
	if os == Linux {
		otherOs = Windows
	}

	programs := []Program{
		{
			Name: "mine",
			Os:   os,
			Path: "mine-path",
		},
		{
			Name: "theirs",
			Os:   otherOs,
			Path: "theirs-path",
		},
	}

	compatible, err := ResolveOS(programs)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if len(compatible) != 1 {
		t.Fatalf("Expected 1 compatible program, but got: %d", len(compatible))
	}
	if compatible[0].Name != "mine" {
		t.Errorf("Expected compatible[0].Name to be 'mine', but got: %s", compatible[0].Name)
	}
}

// TestResolveOSKeepsAnyOS checks that a program that omits `os` — AnyOS, the
// zero value — matches every platform.
func TestResolveOSKeepsAnyOS(t *testing.T) {
	programs := []Program{
		{
			Name: "portable",
			Path: "portable-path",
		},
	}

	compatible, err := ResolveOS(programs)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if len(compatible) != 1 {
		t.Fatalf("Expected 1 compatible program, but got: %d", len(compatible))
	}
	if compatible[0].Name != "portable" {
		t.Errorf("Expected compatible[0].Name to be 'portable', but got: %s", compatible[0].Name)
	}
}

// TestResolveOSEmpty checks the degenerate case of no programs at all.
func TestResolveOSEmpty(t *testing.T) {
	compatible, err := ResolveOS([]Program{})
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if len(compatible) != 0 {
		t.Errorf("Expected 0 compatible programs, but got: %d", len(compatible))
	}
}
