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

![hxlog help terminal mockup]({{ '/public/hxlog_help_mockup.jpeg' | relative_url }})

Output:

```text
hxlog - record and search your shell history

Usage:
  hxlog <command> [arguments]

Commands:
  init zsh        Print the zsh hook script
  add             Record one command (used automatically by the hook)
  top [command]   List your most-used commands from the last 7 days
  clean           Permanently delete all recorded commands
  help            Show this help

Docs: [https://srutherhub.github.io/hxlog/](https://srutherhub.github.io/hxlog/)
```