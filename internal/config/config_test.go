package config

import (
	"reflect"
	"testing"
)

func TestLoadDefaultConfig(t *testing.T) {
	config, err := Load()
	if err != nil {
		t.Errorf("failed to load config: %v", err)
	}

	defaultConfig := DefaultConfiguration()

	if !reflect.DeepEqual(config, defaultConfig) {
		t.Errorf("failed to load config: %v", err)
	}
}

func TestIsIgnored(t *testing.T) {
	config := DefaultConfiguration()

	if !config.IsIgnoredCommand("clear") {
		t.Errorf("expected to IsIgnoredCommand to return true for command clear")
	}

		if !config.IsIgnoredCommand("ls -la") {
		t.Errorf("expected to IsIgnoredCommand to return true for ls -la clear")
	}

	if config.IsIgnoredCommand("git") {
		t.Errorf("expected to IsIgnoredCommand to return false for command clear")
	}
}
