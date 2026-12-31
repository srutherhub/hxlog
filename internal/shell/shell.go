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
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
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
			fmt.Fprintln(m.Stderr, "hxlog: could not load history, see hxlog_error.log")
		}
		return nil
	case "help":
		if _, err := fmt.Fprint(m.Stdout, helptext); err != nil {
			slog.Error("write help", "err", err)
		}
		return nil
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

	return m.printUsage(m.Stdout, commands)
}

func (m *Manager) printUsage(w io.Writer, usage []store.CommandUsage) error {
	if len(usage) == 0 {
		_, err := io.WriteString(w, "No commands recorded in the last 7 days.\n")
		return err
	}

	cell := lipgloss.NewStyle().Padding(0, 1)
	header := cell.Bold(true).Foreground(lipgloss.Cyan)
	faint := lipgloss.NewStyle().Faint(true)
	bold := lipgloss.NewStyle().Bold(true)

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.BrightBlack)).
		Headers("#", "Uses", "Command", "Project").
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return header
			}
			switch col {
			case 0:
				return cell.Align(lipgloss.Right).Faint(true)
			case 1:
				return cell.Align(lipgloss.Right).Bold(true).Foreground(lipgloss.Green)
			}
			return cell
		})

	home, _ := os.UserHomeDir()

	for i, u := range usage {
		r := []rune(u.Command)
		if len(r) > 50 {
			r = append(r[:49], '…')
		}
		program, rest, found := strings.Cut(string(r), " ")
		command := bold.Render(program)
		if found {
			command += " " + rest
		}

		dir := u.Directory
		if rel, err := filepath.Rel(home, dir); home != "" && err == nil && filepath.IsLocal(rel) {
			dir = filepath.Join("~", rel)
		}
		project := filepath.Base(u.Directory) + "\n" + faint.Render(dir)

		t.Row(strconv.Itoa(i+1), strconv.Itoa(u.UsageCount), command, project)
	}

	title := bold.Render("Top commands") + faint.Render(" · last 7 days")
	_, err := lipgloss.Fprintln(w, title+"\n"+t.String())
	return err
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
