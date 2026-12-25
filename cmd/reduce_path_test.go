package cmd

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReducePath(t *testing.T) {
	tests := []struct {
		name  string
		paths []string
		want  string
	}{
		{"empty input", []string{}, ""},
		{"single path", []string{"/a/b/c"}, "/a/b/c"},
		{"identical paths", []string{"/a/b/c", "/a/b/c"}, "/a/b/c"},
		{"shared prefix", []string{"/a/b/c", "/a/b/d"}, "/a/b"},
		{"nested paths", []string{"/a/b", "/a/b/c"}, "/a/b"},
		{"three paths", []string{"/a/b/c", "/a/b/d", "/a/b/e/f"}, "/a/b"},
		{"only root in common", []string{"/a/b", "/c/d"}, "/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := reducePath(tt.paths)
			if err != nil {
				t.Fatalf("reducePath(%q) returned error: %v", tt.paths, err)
			}
			if got != tt.want {
				t.Errorf("reducePath(%q) = %q, want %q", tt.paths, got, tt.want)
			}
		})
	}
}

func TestReducePathMakesRelativePathsAbsolute(t *testing.T) {
	got, err := reducePath([]string{"foo/bar", "foo/baz"})
	if err != nil {
		t.Fatalf("reducePath returned error: %v", err)
	}

	wantAbs, err := filepath.Abs("foo")
	if err != nil {
		t.Fatalf("filepath.Abs: %v", err)
	}
	if got != wantAbs {
		t.Errorf("reducePath = %q, want %q", got, wantAbs)
	}
}

// TestConfigDirsStripsFilenames covers two ${workspaceRoot} regressions:
// loadProject used to feed reducePath the config files themselves, so with a
// single config file ${workspaceRoot} pointed at that file rather than its
// directory (exec.Cmd.Dir then failed with ENOTDIR); and a file discovered
// inside a .run-ide directory used to leave ${workspaceRoot} at .run-ide
// itself instead of climbing to the project root it lives in.
func TestConfigDirsStripsFilenames(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{"single file", []string{"/a/b/main.yml"}, []string{"/a/b"}},
		{"duplicated file", []string{"/a/b/main.yml", "/a/b/main.yml"}, []string{"/a/b", "/a/b"}},
		{"files in same directory", []string{"/a/b/x.yml", "/a/b/y.yml"}, []string{"/a/b", "/a/b"}},
		{"empty input", []string{}, []string{}},
		{".run-ide directory climbs to its parent", []string{"/a/b/.run-ide/main.yml"}, []string{"/a/b"}},
		{"multiple files under .run-ide all climb", []string{"/a/b/.run-ide/x.yml", "/a/b/.run-ide/y.yml"}, []string{"/a/b", "/a/b"}},
		{"single .run-ide.yml file is unaffected", []string{"/a/b/.run-ide.yml"}, []string{"/a/b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := configDirs(tt.files)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("configDirs(%q) = %q, want %q", tt.files, got, tt.want)
			}
		})
	}
}

func TestSplitIntoAbsPaths(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		result, err := splitIntoAbsPaths([]string{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result) != 0 {
			t.Errorf("got %d entries, want 0", len(result))
		}
	})

	t.Run("absolute path splits into segments", func(t *testing.T) {
		result, err := splitIntoAbsPaths([]string{"/path/foo/bar"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result) != 1 {
			t.Fatalf("got %d entries, want 1", len(result))
		}
		want := []string{"path", "foo", "bar"}
		if !reflect.DeepEqual(result[0], want) {
			t.Errorf("got %q, want %q", result[0], want)
		}
	})

	t.Run("relative path is made absolute", func(t *testing.T) {
		result, err := splitIntoAbsPaths([]string{"foo/bar"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		abs, err := filepath.Abs("foo/bar")
		if err != nil {
			t.Fatalf("filepath.Abs: %v", err)
		}
		if want := pathSegments(abs); !reflect.DeepEqual(result[0], want) {
			t.Errorf("got %q, want %q", result[0], want)
		}
	})

	t.Run("one entry per input path", func(t *testing.T) {
		in := []string{"/a", "/b", "/c"}
		result, err := splitIntoAbsPaths(in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result) != len(in) {
			t.Errorf("got %d entries, want %d", len(result), len(in))
		}
	})
}

func TestFindCommonPrefix(t *testing.T) {
	tests := []struct {
		name  string
		paths [][]string
		want  string
	}{
		{"no paths", nil, ""},
		{"empty slice", [][]string{}, ""},
		{"single path", [][]string{{"a", "b", "c"}}, filepath.Join("a", "b", "c")},
		{"identical paths", [][]string{{"a", "b"}, {"a", "b"}}, filepath.Join("a", "b")},
		{"shared prefix", [][]string{{"a", "b", "c"}, {"a", "b", "d"}}, filepath.Join("a", "b")},
		{"no shared prefix", [][]string{{"a", "b"}, {"c", "d"}}, ""},
		{"first path is a prefix of second", [][]string{{"a", "b"}, {"a", "b", "c"}}, filepath.Join("a", "b")},
		{"second path is a prefix of first", [][]string{{"a", "b", "c"}, {"a", "b"}}, filepath.Join("a", "b")},
		{"one empty path", [][]string{{"a", "b"}, {}}, ""},
		{"three paths", [][]string{{"a", "b", "c"}, {"a", "b", "d"}, {"a", "e"}}, "a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("findCommonPrefix(%q) panicked: %v", tt.paths, r)
				}
			}()

			if got := findCommonPrefix(tt.paths); got != tt.want {
				t.Errorf("findCommonPrefix(%q) = %q, want %q", tt.paths, got, tt.want)
			}
		})
	}
}

func TestFindCommonPrefixDoesNotMutateInput(t *testing.T) {
	paths := [][]string{{"a", "b", "c"}, {"a", "b", "d"}}
	want := [][]string{{"a", "b", "c"}, {"a", "b", "d"}}

	findCommonPrefix(paths)

	if !reflect.DeepEqual(paths, want) {
		t.Errorf("input mutated: got %q, want %q", paths, want)
	}
}

func TestCompareStringSlices(t *testing.T) {
	tests := []struct {
		name string
		a, b []string
		want bool
	}{
		{"equal single element", []string{"Hello"}, []string{"Hello"}, true},
		{"different single element", []string{"Hello"}, []string{"World"}, false},
		{"both empty", []string{}, []string{}, true},
		{"both nil", nil, nil, true},
		{"non-empty vs empty", []string{"Hello"}, []string{}, false},
		{"empty vs non-empty", []string{}, []string{"World"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := areSingleStringSliceEqual(tt.a, tt.b); got != tt.want {
				t.Errorf("compareStringSlices(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// pathSegments splits an absolute path into its non-empty path components.
func pathSegments(p string) []string {
	return strings.FieldsFunc(p, func(r rune) bool { return r == filepath.Separator })
}
