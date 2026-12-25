// Package cmd defines the run-ide command line interface.
package cmd

import (
	"log/slog"
	"os"
	"path/filepath"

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
	level := slog.LevelWarn
	if verbose {
		level = slog.LevelDebug
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))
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

	workingDir, err := workspaceRoot(files)
	if err != nil {
		return nil, "", err
	}
	slog.Debug("Loading project", "files", files, "workingDir", workingDir)
	project, err := runide.LoadProject(files...)
	return project, workingDir, err
}

// workspaceRoot is the value of ${workspaceRoot}: the deepest directory holding
// every project file, or its parent when that directory is .runide/.
func workspaceRoot(files []string) (string, error) {
	dirs := make([]string, len(files))
	for i, file := range files {
		dirs[i] = filepath.Dir(file)
	}

	root, err := reducePath(dirs)
	if err != nil {
		return "", err
	}
	if filepath.Base(root) == config.DirectoryName {
		root = filepath.Dir(root)
	}
	return root, nil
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
