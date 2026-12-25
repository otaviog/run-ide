// Package cmd defines the run-ide command line interface.
package cmd

import (
	"log/slog"
	"os"

	"github.com/alecthomas/kong"

	runide "run-ide"
	"run-ide/internal/program"
)

// cli is the root command grammar. list, run and debug are the
// subcommands; run is also the default, so a bare target name (anything that
// isn't a subcommand) is treated as `run-ide run <target>` the way it was under
// cobra's shared root/run Args handling.
type cli struct {
	Config  []string `short:"c" name:"config" help:"project file to load instead of discovering .run.yml (repeatable)"`
	Verbose bool     `short:"v" help:"log what run-ide is doing"`

	List listCmd `cmd:"" help:"List the targets defined in the project"`
	Run  runCmd  `cmd:"" default:"withargs" help:"Run a target, picking one interactively when none is given"`

	Debug debugCmd `cmd:"" help:"Debug a target in an editor, picking one interactively when none is given"`
}

// Execute runs the CLI. It is called by main.
func Execute() {
	var c cli
	parser := kong.Must(
		&c,
		kong.Name("run-ide"),
		kong.Description(`Run the targets defined in your .run.yml file or .run/*.yml directory.\n\nCalled without a target, run-ide shows a picker with every target it found.`),
		kong.UsageOnError(),
	)

	ctx, err := parser.Parse(os.Args[1:])
	parser.FatalIfErrorf(err)

	setupLogging(c.Verbose)

	var exitCode int
	ctx.FatalIfErrorf(ctx.Run(c.Config, &exitCode))

	os.Exit(exitCode)
}

func setupLogging(verbose bool) {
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
