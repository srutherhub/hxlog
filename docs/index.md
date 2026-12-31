---
title: Home
nav_order: 1
---

# hxlog

A shell history tool written in Go. It records every command you run in your terminal, along with where and how it ran, so you can search and rank your history later.

For each command, hxlog records:

- the command text
- the working directory
- the exit code
- the start time and duration

> **Status:** early development. Recording works through the shell hook, and storage and search are coming next. Only zsh is supported right now.

## Install

Clone the repo and install the binary:

```sh
git clone https://github.com/<username>/hxlog.git
cd hxlog
go install .
```

Make sure `~/go/bin` is on your `PATH`, then check:

```sh
which hxlog
```

## Set up the shell hook

Add this line to your `~/.zshrc`:

```sh
eval "$(hxlog init zsh)"
```

Open a new terminal window (or run `source ~/.zshrc`). From then on, every command you run is passed to `hxlog add` automatically.

## Commands

### `hxlog init zsh`

Prints the zsh hook script to standard output. It is meant to be used with `eval` in your `.zshrc`, as shown above. The script registers two zsh hooks:

- `preexec` runs just before a command and saves the command text and start time.
- `precmd` runs just before the next prompt and sends the finished command, with its exit code, to `hxlog add`.

### `hxlog add`

Records one command. The shell hook calls this for you, so you normally never run it by hand.

| Flag      | Description                     |
| --------- | ------------------------------- |
| `--cmd`   | The command text                |
| `--cwd`   | The working directory           |
| `--exit`  | The exit code (0 means success) |
| `--start` | Start time, in Unix seconds     |
| `--end`   | End time, in Unix seconds       |

Example:

```sh
hxlog add --cmd "git status" --cwd "$PWD" --exit 0 \
  --start 1766236510.1 --end 1766236510.9
```

### `hxlog help`

```text
hxlog - record and search your shell history

Usage:
  hxlog <command> [arguments]

Commands:
init zsh Print the zsh hook script. Add this to your ~/.zshrc:
eval "$(hxlog init zsh)"
add Record one command. The shell hook calls this for you.

Flags for add:
--cmd string command text
--cwd string working directory
--exit int exit code
--start float start time, in Unix seconds
--end float end time, in Unix seconds

Example:
hxlog add --cmd "git status" --cwd "$PWD" --exit 0 --start 1766236510.1 --end 1766236510.9
```

## Planned

- Store history in SQLite
- A `top` command to rank your most-used commands
- Interactive
