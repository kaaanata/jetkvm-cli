package main

import (
	"strings"
	"testing"

	"github.com/kaaanata/jetkvm-cli/internal/cli"
)

func TestKeyboardLayoutFromEnvironment(t *testing.T) {
	for value, want := range map[string]string{"": "", "us": "", "IT": "it", "it-mac": "it-mac"} {
		got, err := keyboardLayoutFromEnvironment(func(string) string { return value })
		if err != nil || got != want {
			t.Errorf("layout %q = %q, %v; want %q", value, got, err, want)
		}
	}
	_, err := keyboardLayoutFromEnvironment(func(string) string { return "klingon" })
	if err == nil || !strings.Contains(err.Error(), "JETKVM_KEYBOARD_LAYOUT") {
		t.Fatalf("invalid layout error = %v", err)
	}
}

func TestInvalidKeyboardLayoutFailsAtStartup(t *testing.T) {
	t.Setenv("JETKVM_KEYBOARD_LAYOUT", "klingon")
	if code := run([]string{"version"}); code != cli.ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, cli.ExitUsage)
	}
}
