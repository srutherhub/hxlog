package shell

import (
	"hxlog/internal/store"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

func printUsage(w io.Writer, usage []store.CommandUsage) error {
	if len(usage) == 0 {
		return printScreen(w, "Top", "No commands recorded in the last 7 days.")
	}

	cell := lipgloss.NewStyle().Padding(0, 1)
	header := cell.Bold(true).Foreground(lipgloss.Cyan)
	faint := lipgloss.NewStyle().Faint(true)
	bold := lipgloss.NewStyle().Bold(true)

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Cyan)).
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

	return printScreen(w, "Top · last 7 days", t.String())
}

func printScreen(w io.Writer, title, body string) error {
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Cyan).
		Reverse(true).
		Bold(true).
		Padding(0, 1)

	text := "hxlog · " + title
	width := max(lipgloss.Width(body), lipgloss.Width(text)+2)
	bar := style.Width(width).Render(text)

	_, err := lipgloss.Fprintln(w, bar+"\n"+body)
	return err
}

func printHelp(w io.Writer) error {
	cell := lipgloss.NewStyle().Padding(0, 1)
	header := cell.Bold(true).Foreground(lipgloss.Cyan)
	faint := lipgloss.NewStyle().Faint(true)

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Cyan)).
		Headers("Command", "Description").
		StyleFunc(func(row, col int) lipgloss.Style {
			switch {
			case row == table.HeaderRow:
				return header
			case col == 0:
				return cell.Bold(true)
			}
			return cell
		}).
		Row("init zsh", "Print the zsh hook script").
		Row("add", "Record one command (used by the hook)").
		Row("top [command]", "List your most-used commands from the last 7 days").
		Row("clean", "Permanently delete all recorded commands").
		Row("help", "Show this help")

	body := strings.Join([]string{
		"Record and search your shell history",
		faint.Render("Usage: ") + "hxlog <command> [arguments]",
		t.String(),
		faint.Render("Docs: https://srutherhub.github.io/hxlog/"),
	}, "\n")

	return printScreen(w, "Help", body)
}

func PrintError(w io.Writer, err error) error {
	body := err.Error() + "\n" +
		lipgloss.NewStyle().Faint(true).Render("Run 'hxlog help' to see all commands.")
	return printScreen(w, "Error", body)
}
