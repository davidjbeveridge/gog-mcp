package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/davidbeveridge/gog-mcp/internal/gog"
)

func TestHandleToolsList(t *testing.T) {
	server := newTestServer(t)
	resp := server.handle(context.Background(), Request{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/list",
	})
	if resp.Error != nil {
		t.Fatalf("tools/list error = %+v", resp.Error)
	}
	result := resp.Result.(map[string]any)
	tools := result["tools"].([]map[string]any)
	if len(tools) != 2 {
		t.Fatalf("tools/list count = %d, want 2", len(tools))
	}
}

func TestResourcesReadSummary(t *testing.T) {
	server := newTestServer(t)
	params := json.RawMessage(`{"uri":"capabilities://summary"}`)
	resp := server.handle(context.Background(), Request{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "resources/read",
		Params:  params,
	})
	if resp.Error != nil {
		t.Fatalf("resources/read error = %+v", resp.Error)
	}
}

func newTestServer(t *testing.T) *Server {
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
	return &Server{
		Catalog: catalog,
		Runner:  gog.Runner{Path: "gog"},
		Version: "test",
	}
}
