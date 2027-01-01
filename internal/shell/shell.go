package shell

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"hxlog/internal/config"
	"hxlog/internal/store"
	"io"
	"log/slog"
	"strings"
)

//go:embed zsh.sh
var Zsh string

var (
	ErrInvalidArguments = errors.New("invalid input")
	ErrEmptyCommand     = fmt.Errorf("%w: command cannot be empty", ErrInvalidArguments)
	ErrEmptyDirectory   = fmt.Errorf("%w: working directory cannot be empty", ErrInvalidArguments)
	ErrMissingTimes     = fmt.Errorf("%w: start and end times must be set", ErrInvalidArguments)
	ErrEndBeforeStart   = fmt.Errorf("%w: end time is before start time", ErrInvalidArguments)
	ErrInvalidFlag      = errors.New("invalid argument flag")
	ErrTooManyArguments = errors.New("too many arguments")
	ErrUsageHelpText    = errors.New(helptext)
)

type Entry struct {
	Command   string
	Directory string
	ExitCode  int
	Start     float64
	End       float64
}

type Manager struct {
	Queries *store.Queries
	Config  config.Configuration
	Stdout  io.Writer
	Stderr  io.Writer
}

func (m *Manager) HandleCommand(args []string) error {
	if len(args) < 1 {
		return ErrUsageHelpText
	}

	switch args[0] {
	case "init":
		if len(args) != 2 || args[1] != "zsh" {
			return fmt.Errorf("%w: usage: hxlog init zsh", ErrInvalidArguments)
		}
		if _, err := fmt.Fprint(m.Stdout, Zsh); err != nil {
			slog.Error("write zsh hook", "err", err)
		}
		return nil
	case "add":
		fs := flag.NewFlagSet("add", flag.ContinueOnError)
		fs.SetOutput(m.Stderr)
		cmd := fs.String("cmd", "", "command text")
		cwd := fs.String("cwd", "", "working directory")
		exit := fs.Int("exit", 0, "exit code")
		start := fs.Float64("start", 0, "start time (unix seconds)")
		end := fs.Float64("end", 0, "end time (unix seconds)")
		if err := fs.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return fmt.Errorf("%d %d", ErrInvalidFlag, err)
		}

		entry := Entry{Command: *cmd, Directory: *cwd, ExitCode: *exit, Start: *start, End: *end}
		return report("add", m.handleAdd(entry))
	case "top":
		if len(args) > 2 {
			return fmt.Errorf("%w: usage: hxlog top [command]", ErrTooManyArguments)
		}

		cmd := ""
		if len(args) == 2 {
			cmd = strings.TrimSpace(args[1])
		}
		err := m.handleTop(cmd)
		if err != nil {
			slog.Error("top command error", "msg", err.Error())
		}
		return err
	case "clean":
		if len(args) > 1 {
			return fmt.Errorf("%w: usage: hxlog clean", ErrTooManyArguments)
		}
		err := m.handleClean()
		if err != nil {
			slog.Error("clean command error", "msg", err.Error())
		}
		return err
	case "help":
		if err := printHelp(m.Stdout); err != nil {
			slog.Error("write help", "msg", err)
		}
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func (m *Manager) handleAdd(e Entry) error {
	if m.Config.IsIgnoredCommand(e.Command) {
		return nil
	}

	if strings.TrimSpace(e.Command) == "" {
		return ErrEmptyCommand
	}
	if e.Directory == "" {
		return ErrEmptyDirectory
	}
	if e.Start <= 0 || e.End <= 0 {
		return ErrMissingTimes
	}
	if e.End < e.Start {
		return ErrEndBeforeStart
	}

	err := m.Queries.AddLog(e.Command, e.Directory, e.ExitCode, e.Start, e.End)

	if err != nil {
		return err
	}

	return nil
}

func (m *Manager) handleTop(command string) error {
	commands, err := m.Queries.GetTopLogs(command)
	if err != nil {
		return err
	}

	return printUsage(m.Stdout, commands)
}

func (m *Manager) handleClean() error {
	err := m.Queries.DeleteAllLogs()
	if err != nil {
		return err
	}
	return nil
}

// Reports an error. Returns and error if caused by an invalid input. Otherwise slogs.
func report(name string, err error) error {
	if err == nil || errors.Is(err, ErrInvalidArguments) {
		return err
	}
	slog.Error(name+" command", "err", err)
	return nil
}

const helptext = `hxlog - record and search your shell history

Usage:
  hxlog <command> [arguments]

Commands:
  init zsh        Print the zsh hook script
  add             Record one command (used by the hook)
  top [command]   List your most-used commands from the last 7 days
  help            Show this help

Docs: https://srutherhub.github.io/hxlog/
`
