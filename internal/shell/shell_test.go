package shell

import (
	"bytes"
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

	testValidInit := []string{"init", "zsh"}
	err = sm.HandleCommand(testValidInit)
	if err != nil {
		t.Errorf("expected hxlog init zsh not to error, %d", err)
	}
}
