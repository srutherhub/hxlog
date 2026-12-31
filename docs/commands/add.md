---
title: hxlog add
parent: Commands
nav_order: 2
---

## `hxlog add`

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