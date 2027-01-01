package iptables

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunCleanup(t *testing.T) {
	original := executeCommandWithInput
	t.Cleanup(func() { executeCommandWithInput = original })
	calls := 0
	executeCommandWithInput = func(name string, args []string, input string) error {
		calls++
		return original(name, args, input)
	}
	path := filepath.Join(t.TempDir(), "cleanup")
	t.Setenv("CLEANUP_LOG", path)
	err := RunCleanup(`
# Missing rules must not interrupt cleanup.
false 2>/dev/null || true
echo first >> "$CLEANUP_LOG"
echo second >> "$CLEANUP_LOG"
`)
	if err != nil || calls != 1 {
		t.Fatalf("cleanup ran %d times: %v", calls, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "first\nsecond\n" {
		t.Fatalf("cleanup output = %q, %v", got, err)
	}
	if RunCleanup("false\ntrue") == nil {
		t.Fatal("unexpected failure was ignored")
	}
}
