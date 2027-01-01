package shell

import (
	"bytes"
	"errors"
	"fmt"
	"hxlog/internal/config"
	"hxlog/internal/store/storetest"
	"os"
	"testing"
)

func dependencies(t *testing.T) *Manager {
	storeManager := storetest.New(t)
	storeManager.Initialize()
	storeManager.Migrate()

	queries := storeManager.NewQueries()

	err := config.InstallConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "hxlog: ", err)
	}

	appConfiguration, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "hxlog: ", err)
	}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	sm := &Manager{
		Queries: queries,
		Config:  appConfiguration,
		Stdout:  stdout,
		Stderr:  stderr,
	}
	return sm
}
func TestHandleCommand(t *testing.T) {
	sm := dependencies(t)

	testEmptyCommand := []string{"", "", ""}
	err := sm.HandleCommand(testEmptyCommand)
	if err == nil {
		t.Errorf("expected error with empty string args")
	}

	var testNilCommand []string
	err = sm.HandleCommand(testNilCommand)
	if err != nil {
		t.Errorf("expected not to throw an err, got %v", err)
	}
}

func TestHandleInit(t *testing.T) {
	sm := dependencies(t)

	testInvalidInit := []string{"init", ""}
	err := sm.HandleCommand(testInvalidInit)
	if err == nil {
		t.Errorf("expected hxlog init zsh throw to error, %v", err)
	}

	testValidInit := []string{"init", "zsh"}
	err = sm.HandleCommand(testValidInit)
	if err != nil {
		t.Errorf("expected hxlog init zsh not to error, %v", err)
	}
}

func TestHandleAdd(t *testing.T) {
	sm := dependencies(t)

	testNilAdd := []string{"add"}
	err := sm.HandleCommand(testNilAdd)
	if !errors.Is(err, ErrEmptyCommand) {
		t.Errorf("expected ErrEmptyCommand, got %v", err)
	}

	testEmptyCmd := []string{"add", "--cmd", "", "--cwd", "/home/test", "--start", "1", "--end", "2"}
	err = sm.HandleCommand(testEmptyCmd)
	if !errors.Is(err, ErrEmptyCommand) {
		t.Errorf("expected ErrEmptyCommand, got %v", err)
	}

	testEmptyDir := []string{"add", "--cmd", "git status", "--cwd", "", "--start", "1", "--end", "2"}
	err = sm.HandleCommand(testEmptyDir)
	if !errors.Is(err, ErrEmptyDirectory) {
		t.Errorf("expected ErrEmptyDirectory, got %v", err)
	}

	testEmptyTimes := []string{"add", "--cmd", "git status", "--cwd", "/home/test"}
	err = sm.HandleCommand(testEmptyTimes)
	if err == nil {
		t.Errorf("expected ErrMissingTimes, got %v", err)
	}

	testEndBeforeStart := []string{"add", "--cmd", "git status", "--cwd", "/home/test", "--start", "2", "--end", "1"}
	err = sm.HandleCommand(testEndBeforeStart)
	if err == nil {
		t.Errorf("expected ErrEndBeforeStart, got %v", err)
	}

	testInvalidFlags := []string{"add", "--badflag", "hello", "--badflag2", "yes"}
	err = sm.HandleCommand(testInvalidFlags)
	if err == nil {
		t.Errorf("expected ErrInvalidFlag, got %v", err)
	}

	testValidAdd := []string{"add", "--cmd", "git status", "--cwd", "/home/test", "--start", "1", "--end", "2"}
	err = sm.HandleCommand(testValidAdd)
	if err != nil {
		t.Errorf("expected not to throw an err, got %v", err)
	}

	testIgnoredAdd := []string{"add", "--cmd", "clear", "--cwd", "/home/test", "--start", "1", "--end", "2"}
	err = sm.HandleCommand(testIgnoredAdd)
	if err != nil {
		t.Errorf("expected not to throw an err, got %v", err)
	}
}

func TestHelpCommand(t *testing.T) {
	sm := dependencies(t)

	testHelp := []string{"help"}
	err := sm.HandleCommand(testHelp)
	if err != nil {
		t.Errorf("expected not to error out")
	}
}

func TestHandleTop(t *testing.T) {
	sm := dependencies(t)

	testTooManyArgs := []string{"top", "ssh", "ps"}
	err := sm.HandleCommand(testTooManyArgs)
	if !errors.Is(err, ErrTooManyArguments) {
		t.Errorf("expected ErrTooManyArguments, got %v", err)
	}

	addValue := []string{"add", "--cmd", "git status", "--cwd", "/home/test", "--start", "1", "--end", "2"}
	err = sm.HandleCommand(addValue)
	err = sm.HandleCommand(addValue)
	err = sm.HandleCommand(addValue)
	err = sm.HandleCommand(addValue)
	err = sm.HandleCommand(addValue)
	if err != nil {
		t.Errorf("expected not to throw an err, got %v", err)
	}

	testValidTop := []string{"top"}
	err = sm.HandleCommand(testValidTop)
	if err != nil {
		t.Errorf("expected not to throw an err, got %v", err)
	}

	testValidTopWithCmd := []string{"top", "git"}
	err = sm.HandleCommand(testValidTopWithCmd)
	if err != nil {
		t.Errorf("expected not to throw an err, got %v", err)
	}
}

func TestCleanCommand(t *testing.T) {
	sm := dependencies(t)

	testTooManyArgs := []string{"clean", "test"}
	err := sm.HandleCommand(testTooManyArgs)
	if !errors.Is(err, ErrTooManyArguments) {
		t.Errorf("expected not to throw an err, got %v", err)
	}

	testValidClean := []string{"clean"}
	err = sm.HandleCommand(testValidClean)
	if err != nil {
		t.Errorf("expected not to throw an err, got %v", err)
	}
}
