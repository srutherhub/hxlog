package config

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

func Load() (Configuration, error) {
	cfg := DefaultConfiguration()
	dir, err := os.UserConfigDir()
	if err != nil {
		return Configuration{}, fmt.Errorf("find config directory: %w", err)
	}

	CONFIG_PATH := filepath.Join(dir, "hxlog", "config.toml")

	_, err = toml.DecodeFile(CONFIG_PATH, &cfg)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return Configuration{}, fmt.Errorf("load config %s: %w", CONFIG_PATH, err)
	}
	return cfg, nil
}

//go:embed config.example.toml
var defaultConfig []byte

func InstallConfig() error {
	base, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("find config directory: %w", err)
	}
	path := filepath.Join(base, "hxlog", "config.toml")

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}

	if _, err := f.Write(defaultConfig); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func DefaultConfiguration() Configuration {
	return Configuration{IgnoredCommands: []string{"ls", "cd", "pwd", "clear", "hxlog"}}
}

type Configuration struct {
	IgnoredCommands []string `toml:"ignore_commands"`
}

func (c *Configuration) IsIgnoredCommand(command string) bool {
	cmd := strings.Split(command, " ")
	return slices.Contains(c.IgnoredCommands, cmd[0])
}
