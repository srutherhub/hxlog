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
	ErrEmptyCommand    = errors.New("command cannot be empty")
	ErrEmptyDirectory  = errors.New("working directory cannot be empty")
	ErrMissingTimes    = errors.New("start and end times must be set")
	ErrEndBeforeStart  = errors.New("end time is before start time")
	ErrInvalidFlag     = errors.New("invalid argument flag")
	ErrTooManyArguments = errors.New("too many arguments")
	ErrUsageHelpText = errors.New(helptext)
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
		if len(args) < 2 || args[1] != "zsh" {
			return errors.New("usage: hxlog init zsh")
		}
		_, err := fmt.Fprint(m.Stdout, Zsh)
		return err
	case "add":
		fs := flag.NewFlagSet("add", flag.ContinueOnError)
		fs.SetOutput(m.Stderr)
		cmd := fs.String("cmd", "", "command text")
		cwd := fs.String("cwd", "", "working directory")
		exit := fs.Int("exit", 0, "exit code")
		start := fs.Float64("start", 0, "start time (unix seconds)")
		end := fs.Float64("end", 0, "end time (unix seconds)")
		if err := fs.Parse(args[1:]); err != nil {
			return fmt.Errorf("%d %d", ErrInvalidFlag, err)
		}
		entry := Entry{Command: *cmd, Directory: *cwd, ExitCode: *exit, Start: *start, End: *end}

		err := m.handleAdd(entry)
		if err != nil {
			slog.Error(err.Error())
		}
		return err
	case "top":
		if len(args) > 2 {
			return fmt.Errorf("%d: usage hxlog top [command]", ErrTooManyArguments)
		}
	
		cmd := ""
		if (len(args) == 2) {
			cmd = strings.TrimSpace(args[1])
		}
		err := m.handleTop(cmd)
		if err != nil {
			fmt.Println(err)
		}
		return nil
	case "help":
		_, err := fmt.Fprint(m.Stdout, helptext)
		return err

	default:
		return fmt.Errorf("unknown command %q\n\n.", args[0])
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

	for _, cmd := range commands {
		fmt.Println(cmd.Command)
	}

	return nil
}

const helptext = `hxlog - record and search your shell history

Usage:
  hxlog <command> [arguments]

Commands:
  init zsh    Print the zsh hook script. Add this to your ~/.zshrc:
                eval "$(hxlog init zsh)"
  add         Record one command. The shell hook calls this for you.

Flags for add:
  --cmd string     command text
  --cwd string     working directory
  --exit int       exit code
  --start float    start time, in Unix seconds
  --end float      end time, in Unix seconds

Example:
  hxlog add --cmd "git status" --cwd "$PWD" --exit 0 --start 1766236510.1 --end 1766236510.9
`
