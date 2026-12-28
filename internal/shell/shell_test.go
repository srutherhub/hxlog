package shell

import (
	"bytes"
	"errors"
	"testing"
)

func TestHandleCommand(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	sm := &Manager{
		Stdout: stdout,
		Stderr: stderr,
	}

	testEmptyCommand := []string{"", "", ""}
	err := sm.HandleCommand(testEmptyCommand)
	if err == nil {
		t.Errorf("expected error with empty string args")
	}

	var testNilCommand []string
	err = sm.HandleCommand(testNilCommand)
	if err == nil {
		t.Errorf("expected error with nil args array")
	}
}

func TestHandleInit(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	sm := &Manager{
		Stdout: stdout,
		Stderr: stderr,
	}

	testInvalidInit := []string{"init", ""}
	err := sm.HandleCommand(testInvalidInit)
	if err == nil {
		t.Errorf("expected hxlog init zsh throw to error, %d", err)
	}

	testValidInit := []string{"init", "zsh"}
	err = sm.HandleCommand(testValidInit)
	if err != nil {
		t.Errorf("expected hxlog init zsh not to error, %d", err)
	}
}

func TestHandleAdd(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	sm := &Manager{
		Stdout: stdout,
		Stderr: stderr,
	}

	testNilAdd := []string{"add"}
	err := sm.HandleCommand(testNilAdd)
	if !errors.Is(err, ErrEmptyCommand) {
		t.Errorf("expected ErrEmptyCommand, got %d", err)
	}

	testEmptyCmd := []string{"add", "--cmd", "", "--cwd", "/home/test", "--start", "1", "--end", "2"}
	err = sm.HandleCommand(testEmptyCmd)
	if !errors.Is(err, ErrEmptyCommand) {
		t.Errorf("expected ErrEmptyCommand, got %d", err)
	}

	testEmptyDir := []string{"add", "--cmd", "git status", "--cwd", "", "--start", "1", "--end", "2"}
	err = sm.HandleCommand(testEmptyDir)
	if !errors.Is(err, ErrEmptyDirectory) {
		t.Errorf("expected ErrEmptyDirectory, got %d", err)
	}

	testEmptyTimes := []string{"add", "--cmd", "git status", "--cwd", "/home/test"}
	err = sm.HandleCommand(testEmptyTimes)
	if err == nil {
		t.Errorf("expected ErrMissingTimes, got %d", err)
	}

	testEndBeforeStart := []string{"add", "--cmd", "git status", "--cwd", "/home/test", "--start", "2", "--end", "1"}
	err = sm.HandleCommand(testEndBeforeStart)
	if err == nil {
		t.Errorf("expected ErrEndBeforeStart, got %d", err)
	}

	testInvalidFlags := []string{"add", "--badflag", "hello", "--badflag2", "yes"}
	err = sm.HandleCommand(testInvalidFlags)
	if err == nil {
		t.Errorf("expected ErrInvalidFlag, got %d", err)
	}
	
}

func TestHelpCommand(t *testing.T) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	sm := &Manager{
		Stdout: stdout,
		Stderr: stderr,
	}

	testHelp := []string{"help"}
	err := sm.HandleCommand(testHelp)
	if err != nil {
		t.Errorf("expected not to error out")
	}
}
