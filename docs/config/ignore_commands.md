---
title: ignore_commands
parent: Configuration
nav_order: 1
---

## `ignore_commands`

Prevents certain commands from being recorded. The default `config.toml` includes these:

```toml
# Commands to ignore. hxlog will not track these.
ignore_commands = ["ls", "cd", "pwd", "clear", "hxlog"]
```

Each entry is matched against the command name only, so `"ls"` also ignores `ls -la`.