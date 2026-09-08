package cmd

import (
	"os"
	"path/filepath"
	"runtime"
)

// logFilePath returns the file run-ide appends its logs to, in the
// conventional per-user log location for the host OS.
func logFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return logFilePathFor(runtime.GOOS, home)
}

// logFilePathFor is logFilePath's logic, parameterized on GOOS and home so
// every branch can be exercised from a single test run regardless of host
// OS. Windows keeps the machine-wide ProgramData location: unlike /var/log
// and ~/Library/Logs it's writable by regular users out of the box, so there
// is no permission reason to make it per-user too.
func logFilePathFor(goos, home string) string {
	switch goos {
	case "windows":
		base := os.Getenv("ProgramData")
		if base == "" {
			base = `C:\ProgramData`
		}
		return base + `\run-ide\run-ide.log`
	case "darwin":
		return home + "/Library/Logs/run-ide/run-ide.log"
	default:
		return home + "/.local/state/run-ide/run-ide.log"
	}
}

// openLogFile creates run-ide's log directory if it doesn't exist yet and
// opens its log file for appending.
func openLogFile() (*os.File, error) {
	path := logFilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
}
