---
title: Configuration
nav_order: 2
---

# Configuration
 
This document outlines the available configuration options in `config.toml` and how to use them.
 
## Finding config.toml
 
| OS    | Location                                           |
|-------|----------------------------------------------------|
| macOS | `~/Library/Application Support/hxlog/config.toml`  |
| Linux | `~/.config/hxlog/config.toml`                      |

## ignore_commands
 
Prevents certain commands from being logged. The commands below include by default in `config.toml`.
 
```toml
# Commands to ignore. hxlog will not track these.
ignore_commands = ["ls", "cd", "pwd", "clear", "hxlog"]
```
 
Each entry is matched against the command name only, so `"ls"` also ignores `ls -la`.
