---
title: hxlog init
parent: Commands
nav_order: 1
---

## `hxlog init zsh`

Prints the zsh hook script to standard output. Add this line to your `~/.zshrc`:

```sh
eval "$(hxlog init zsh)"
```

Then open a new terminal window or run `source ~/.zshrc`.

The script registers two zsh hooks:

- `preexec` runs just before a command and saves the command text and start time.
- `precmd` runs just before the next prompt and sends the finished command, with its exit code, to `hxlog add`.