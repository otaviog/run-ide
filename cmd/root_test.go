package cmd

import "testing"

func TestWorkspaceRoot(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  string
	}{
		{"single file", []string{"/repo/.runide.yml"}, "/repo"},
		{"one file in .runide", []string{"/repo/.runide/main.yaml"}, "/repo"},
		{"many files in .runide", []string{"/repo/.runide/a.yml", "/repo/.runide/b.yml"}, "/repo"},
		{"explicit files in sibling dirs", []string{"/repo/a/x.yml", "/repo/b/y.yml"}, "/repo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := workspaceRoot(tt.files)
			if err != nil {
				t.Fatalf("workspaceRoot(%q) returned error: %v", tt.files, err)
			}
			if got != tt.want {
				t.Errorf("workspaceRoot(%q) = %q, want %q", tt.files, got, tt.want)
			}
		})
	}
}
