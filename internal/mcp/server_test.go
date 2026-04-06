package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/davidbeveridge/gog-mcp/internal/gog"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestToolsList(t *testing.T) {
	_, session := connectTestServer(t, gog.Runner{Path: "gog"})
	defer session.Close()

	var names []string
	for tool, err := range session.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatalf("Tools() error = %v", err)
		}
		names = append(names, tool.Name)
	}
	if len(names) != 2 {
		t.Fatalf("tool count = %d, want 2", len(names))
	}
}

func TestReadSummaryResource(t *testing.T) {
	_, session := connectTestServer(t, gog.Runner{Path: "gog"})
	defer session.Close()

	res, err := session.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: "capabilities://summary"})
	if err != nil {
		t.Fatalf("ReadResource() error = %v", err)
	}
	if len(res.Contents) != 1 {
		t.Fatalf("contents len = %d, want 1", len(res.Contents))
	}
	if got := res.Contents[0].Text; got == "" {
		t.Fatalf("summary resource text is empty")
	}
}

func TestCallToolSuccess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test uses a POSIX shell stub")
	}

	runner := gog.Runner{Path: writeStubGog(t)}
	_, session := connectTestServer(t, runner)
	defer session.Close()

	res, err := session.CallTool(context.Background(), &sdk.CallToolParams{
		Name:      "gog_calendar_create",
		Arguments: map[string]any{"calendarid": "primary", "summary": "Demo", "with_meet": true},
	})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if res.IsError {
		t.Fatalf("CallTool() returned tool error")
	}
	if res.StructuredContent == nil {
		t.Fatalf("StructuredContent is nil")
	}
}

func connectTestServer(t *testing.T, runner gog.Runner) (*Server, *sdk.ClientSession) {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "gog", "testdata", "schema_fixture.json"))
	if err != nil {
		t.Fatalf("ReadFile fixture: %v", err)
	}
	var doc gog.SchemaDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("Unmarshal fixture: %v", err)
	}
	catalog, err := gog.BuildCatalog(&doc)
	if err != nil {
		t.Fatalf("BuildCatalog: %v", err)
	}

	server := NewServer(catalog, runner, "test")
	client := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "test"}, nil)
	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	if _, err := server.sdk.Connect(context.Background(), serverTransport, nil); err != nil {
		t.Fatalf("server.Connect() error = %v", err)
	}
	session, err := client.Connect(context.Background(), clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect() error = %v", err)
	}
	return server, session
}

func writeStubGog(t *testing.T) string {
	t.Helper()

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
	return scriptPath
}
