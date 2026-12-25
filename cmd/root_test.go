package cmd

import "testing"

func TestConfigDirsCommonRoot(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  string
	}{
		{"single file", []string{"/repo/.run-ide.yml"}, "/repo"},
		{"one file in .run-ide", []string{"/repo/.run-ide/main.yaml"}, "/repo"},
		{"many files in .run-ide", []string{"/repo/.run-ide/a.yml", "/repo/.run-ide/b.yml"}, "/repo"},
		{"explicit files in sibling dirs", []string{"/repo/a/x.yml", "/repo/b/y.yml"}, "/repo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := reducePath(configDirs(tt.files))
			if err != nil {
				t.Fatalf("reducePath(configDirs(%q)) returned error: %v", tt.files, err)
			}
			if got != tt.want {
				t.Errorf("reducePath(configDirs(%q)) = %q, want %q", tt.files, got, tt.want)
			}
		})
	}
}
