package pickermemory

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMemoryKeepsEntriesApart(t *testing.T) {
	// The directory does not exist yet, as on the first run.
	memory := Memory{path: filepath.Join(t.TempDir(), "run-ide", "picker-memory.yaml")}

	entries := map[Key][]string{
		{File: "/a.yml", Program: "tests"}: {"new, with: punctuation", "[x] #1"},
		{File: "/b.yml", Program: "tests"}: {"b"},
		{Program: "tests"}:                 {"no file"},
		{File: "/a.yml"}:                   {"no program"},
	}
	if err := memory.Remember(Key{File: "/a.yml", Program: "tests"}, []string{"old"}); err != nil {
		t.Fatal(err)
	}
	for key, names := range entries {
		if err := memory.Remember(key, names); err != nil {
			t.Fatal(err)
		}
	}

	entries[Key{Program: "unknown"}] = nil
	for key, want := range entries {
		got, err := memory.Recall(key)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Recall(%+v) = %q, want %q", key, got, want)
		}
	}
}

func TestMemoryIgnoresZeroKey(t *testing.T) {
	memory := Memory{path: filepath.Join(t.TempDir(), "picker-memory.yaml")}
	if err := memory.Remember(Key{}, []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(memory.path); !os.IsNotExist(err) {
		t.Errorf("Expected no file for the zero key, but got: %v", err)
	}
}

func TestMemoryKeepsUnreadableFile(t *testing.T) {
	const broken = "entries: {"
	memory := Memory{path: filepath.Join(t.TempDir(), "picker-memory.yaml")}
	if err := os.WriteFile(memory.path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := memory.Remember(Key{Program: "x"}, []string{"a"}); err == nil {
		t.Error("Expected an error for a broken file, but got nil")
	}
	if got, err := os.ReadFile(memory.path); err != nil || string(got) != broken {
		t.Errorf("Expected the file untouched, but got: %q, %v", got, err)
	}
}
