---
title: Home
nav_order: 1
---

# Home

A shell history tool written in Go. It records every command you run in your terminal, along with where and how it ran, so you can search and rank your history later.

For each command, hxlog records:

- the command text
- the working directory
- the exit code
- the start time and duration

> **Status:** early development. Recording works through the shell hook, and `hxlog top` ranks your recent commands. Search is coming next. Only zsh is supported right now.

## Install

Clone the repo and install the binary:

```sh
git clone https://github.com/srutherhub/hxlog.git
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

Open a new terminal window (or run `source ~/.zshrc`). From then on, every command you run is passed to `hxlog add` automatically, except those listed in [`ignore_commands`](configuration/ignore_commands.html).

## Documentation

- [Commands](commands/index.html): all commands and flags
- [Configuration](configuration/index.html): options in `config.toml`
