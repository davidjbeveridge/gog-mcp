package gog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildCatalogNormalizesTools(t *testing.T) {
	doc := loadFixture(t, "schema_fixture.json")
	catalog, err := BuildCatalog(doc)
	if err != nil {
		t.Fatalf("BuildCatalog() error = %v", err)
	}

	if catalog.ToolCount != 2 {
		t.Fatalf("ToolCount = %d, want 2", catalog.ToolCount)
	}

	tool := catalog.ByName["gog_calendar_create"]
	if tool == nil {
		t.Fatalf("expected gog_calendar_create tool to exist")
	}
	if tool.Product != "calendar" {
		t.Fatalf("Product = %q, want calendar", tool.Product)
	}
	if tool.InputSchema["type"] != "object" {
		t.Fatalf("unexpected input schema: %#v", tool.InputSchema)
	}
}

func TestSanitizeSegmentsForToolNames(t *testing.T) {
	got := sanitizeSegments([]string{"agent", "exit-codes"})
	want := []string{"agent", "exit_codes"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sanitizeSegments()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestBuildArgv(t *testing.T) {
	tool := Tool{
		Name:        "gog_calendar_create",
		CommandPath: []string{"calendar", "create"},
		Flags: []ToolField{
			{Name: "summary", SourceName: "summary", Type: "string"},
			{Name: "with_meet", SourceName: "with-meet", Type: "bool"},
			{Name: "attachment", SourceName: "attachment", Type: "[]string"},
		},
		Positionals: []ToolField{
			{Name: "calendar_id", SourceName: "calendarId", Type: "string", Required: true},
		},
	}
	argv, err := buildArgv(tool, map[string]any{
		"calendar_id": "primary",
		"summary":     "Review",
		"with_meet":   true,
		"attachment":  []any{"https://example.com/a", "https://example.com/b"},
	})
	if err != nil {
		t.Fatalf("buildArgv() error = %v", err)
	}

	want := []string{
		"calendar", "create", "primary",
		"--attachment", "https://example.com/a",
		"--attachment", "https://example.com/b",
		"--summary=Review",
		"--with-meet=true",
	}
	if len(argv) != len(want) {
		t.Fatalf("argv len = %d, want %d (%v)", len(argv), len(want), argv)
	}
	for i := range want {
		if argv[i] != want[i] {
			t.Fatalf("argv[%d] = %q, want %q", i, argv[i], want[i])
		}
	}
}

func loadFixture(t *testing.T, name string) *SchemaDocument {
	t.Helper()
	path := filepath.Join("testdata", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	var doc SchemaDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("Unmarshal(%s): %v", path, err)
	}
	return &doc
}
