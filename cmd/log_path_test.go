package cmd

import "testing"

func TestLogFilePathFor(t *testing.T) {
	tests := []struct {
		name        string
		goos        string
		home        string
		programData string
		want        string
	}{
		{"linux", "linux", "/home/alice", "", "/home/alice/.local/state/run-ide/run-ide.log"},
		{"darwin", "darwin", "/Users/alice", "", "/Users/alice/Library/Logs/run-ide/run-ide.log"},
		{"windows default ProgramData", "windows", `C:\Users\alice`, "", `C:\ProgramData\run-ide\run-ide.log`},
		{"windows honors ProgramData env", "windows", `C:\Users\alice`, `D:\CustomData`, `D:\CustomData\run-ide\run-ide.log`},
		{"unknown GOOS falls back like linux", "plan9", "/home/alice", "", "/home/alice/.local/state/run-ide/run-ide.log"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ProgramData", tt.programData)
			got := logFilePathFor(tt.goos, tt.home)
			if got != tt.want {
				t.Errorf("logFilePathFor(%q, %q) = %q, want %q", tt.goos, tt.home, got, tt.want)
			}
		})
	}
}
