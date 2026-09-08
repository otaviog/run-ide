// Package cmd defines the run-ide command line interface.
package cmd

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	runide "run-ide"
	"run-ide/internal/config"
	"run-ide/internal/program"
)

var (
	configFiles []string
	verbose     bool

	// exitCode carries the status of the program run-ide launched, so the shell
	// sees the same code the program returned.
	exitCode int
)

var rootCmd = &cobra.Command{
	Use:   "run-ide [target]",
	Short: "An IDE to run your projects",
	Long: `Run the targets defined in your .run.yml file or .run/*.yml directory.

Called without a target, run-ide shows a picker with every target it found.`,
	Args:          cobra.MaximumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: false,
	RunE: func(_ *cobra.Command, args []string) error {
		return runTarget(targetFrom(args))
	},
}

// Execute runs the CLI. It is called by main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}

	os.Exit(exitCode)
}

func init() {
	rootCmd.PersistentFlags().StringSliceVarP(&configFiles, "config", "c", nil,
		"project file to load instead of discovering .run.yml (repeatable)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false,
		"log what run-ide is doing")

	rootCmd.PersistentPreRun = func(_ *cobra.Command, _ []string) {
		setupLogging()
	}

	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(runCmd)
}

// targetFrom reads the optional target argument shared by the root command and
// `run`, both of which accept at most one.
func targetFrom(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func setupLogging() {
	stderrLevel := slog.LevelWarn
	if verbose {
		stderrLevel = slog.LevelDebug
	}
	handlers := []slog.Handler{
		slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: stderrLevel}),
	}

	if logFile, err := openLogFile(); err != nil {
		slog.Warn("could not open log file, logging to stderr only", "path", logFilePath(), "error", err)
	} else {
		// The log file always keeps full detail, independent of --verbose:
		// it exists so a quiet run can still be diagnosed after the fact.
		// JSON, not text, so it lines up with lnav's builtin "bunyan" format
		// (same time/level/msg field names) instead of its low-confidence
		// logfmt guesser, which mis-parses some of our lines.
		handlers = append(handlers, slog.NewJSONHandler(logFile, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}

	slog.SetDefault(slog.New(newMultiHandler(handlers...)))
	slog.Info("=== Starting new session ===")
}

// loadProject reads the project from the files given with --config, or from
// the ones discovered by walking up from the working directory.
func loadProject() (*runide.Project, string, error) {
	files := configFiles
	if len(files) == 0 {
		discovered, err := config.DiscoverFromCwd()
		if err != nil {
			return nil, "", err
		}
		files = discovered
	}

	workingDir, err := reducePath(configDirs(files))
	if err != nil {
		return nil, "", err
	}
	slog.Debug("Loading project", "files", files, "workingDir", workingDir)
	project, err := runide.LoadProject(files...)
	return project, workingDir, err
}

func getVariableTable(arguments map[string]program.Argument, workingDir string) *runide.VariableTable {
	table := runide.NewVariableTable(func(argName string) (string, bool, error) {
		arg, foundArg := arguments[argName]
		if foundArg {
			// TODO: choose first value for now, let user choose when more than one
			return arg.DefaultValues[0], true, nil
		}
		return "", false, nil
	})

	runide.AddDefaultVariables(&table, workingDir)
	return &table
}
