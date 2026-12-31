---
title: hxlog help
parent: Commands
nav_order: 4
---

## `hxlog help`

Prints the list of commands and how to use them.

```sh
hxlog help
```

Output:

```text
hxlog - record and search your shell history

Usage:
  hxlog <command> [arguments]

Commands:
init zsh Print the zsh hook script. Add this to your ~/.zshrc:
eval "$(hxlog init zsh)"
add Record one command. The shell hook calls this for you.
top List your most-used commands from the last 7 days.

Flags for add:
--cmd string command text
--cwd string working directory
--exit int exit code
--start float start time, in Unix seconds
--end float end time, in Unix seconds

Usage for top:
hxlog top [command]

Example:
hxlog add --cmd "git status" --cwd "$PWD" --exit 0 --start 1766236510.1 --end 1766236510.9
hxlog top ssh
```