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
		want := []string{"/path/foo/bar"}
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
		if !reflect.DeepEqual(result[0], []string{abs}) {
			t.Errorf("got %q, want %q", result[0], []string{abs})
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
