package gog

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRunnerRunToolWithStubbedGog(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test uses a POSIX shell stub")
	}

	dir := t.TempDir()
	scriptPath := filepath.Join(dir, "gog")
	script := `#!/usr/bin/env bash
set -euo pipefail
if [[ "$1" == "calendar" && "$2" == "create" ]]; then
  printf '{"ok":true,"argv":["%s","%s","%s","%s","%s","%s","%s"]}\n' "$1" "$2" "$3" "$4" "$5" "$6" "$7"
  exit 0
fi
echo "unexpected args: $*" >&2
exit 17
`
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatalf("WriteFile(stub): %v", err)
	}

	tool := Tool{
		Name:        "gog_calendar_create",
		CommandPath: []string{"calendar", "create"},
		GogPath:     "gog calendar create",
		Flags: []ToolField{
			{Name: "summary", SourceName: "summary", Type: "string"},
			{Name: "with_meet", SourceName: "with-meet", Type: "bool"},
		},
		Positionals: []ToolField{
			{Name: "calendar_id", SourceName: "calendarId", Type: "string", Required: true},
		},
	}

	result, err := Runner{Path: scriptPath}.RunTool(context.Background(), tool, map[string]any{
		"calendar_id": "primary",
		"summary":     "Demo",
		"with_meet":   true,
	})
	if err != nil {
		t.Fatalf("RunTool() error = %v", err)
	}
	if result.ExitCode != 0 {
		t.Fatalf("ExitCode = %d, want 0", result.ExitCode)
	}
}
