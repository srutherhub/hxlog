package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/BurntSushi/toml"
)

type Manager struct {
}

func (m *Manager) Load() (Configuration, error) {
	var cfg Configuration
	dir, err := os.UserConfigDir()
	if err != nil {
		return Configuration{}, fmt.Errorf("find home directory: %w", err)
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

type Configuration struct {
	IgnoredCommands []string `toml:"ignore_commands"`
}

func (c *Configuration) IsIgnoredCommand(command string) bool {
	return slices.Contains(c.IgnoredCommands, command)
}
