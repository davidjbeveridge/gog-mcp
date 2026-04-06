package gog

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Catalog struct {
	Build     string            `json:"build"`
	ToolCount int               `json:"tool_count"`
	Tools     []Tool            `json:"tools"`
	ByName    map[string]*Tool  `json:"-"`
	ByProduct map[string][]Tool `json:"-"`
	Products  []string          `json:"products"`
}

type Tool struct {
	Name         string         `json:"name"`
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	Product      string         `json:"product"`
	CommandPath  []string       `json:"command_path"`
	GogPath      string         `json:"gog_path"`
	Usage        string         `json:"usage,omitempty"`
	Mutating     bool           `json:"mutating"`
	InputSchema  map[string]any `json:"input_schema"`
	Flags        []ToolField    `json:"flags,omitempty"`
	Positionals  []ToolField    `json:"positionals,omitempty"`
	OriginalHelp string         `json:"original_help,omitempty"`
}

type ToolField struct {
	Name        string   `json:"name"`
	SourceName  string   `json:"source_name"`
	Type        string   `json:"type"`
	Description string   `json:"description,omitempty"`
	Required    bool     `json:"required,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Default     string   `json:"default,omitempty"`
	Repeated    bool     `json:"repeated,omitempty"`
}

var hiddenFlagNames = map[string]struct{}{
	"help":         {},
	"version":      {},
	"color":        {},
	"json":         {},
	"plain":        {},
	"results-only": {},
}

func BuildCatalog(doc *SchemaDocument) (*Catalog, error) {
	catalog := &Catalog{
		Build:     doc.Build,
		ByName:    make(map[string]*Tool),
		ByProduct: make(map[string][]Tool),
	}

	var tools []Tool
	walkCommand(doc.Command, nil, &tools)
	sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })

	for i := range tools {
		tool := tools[i]
		if _, exists := catalog.ByName[tool.Name]; exists {
			return nil, fmt.Errorf("duplicate tool name generated: %s", tool.Name)
		}
		catalog.ByName[tool.Name] = &tools[i]
		catalog.ByProduct[tool.Product] = append(catalog.ByProduct[tool.Product], tool)
	}

	for product := range catalog.ByProduct {
		catalog.Products = append(catalog.Products, product)
	}
	sort.Strings(catalog.Products)

	catalog.Tools = tools
	catalog.ToolCount = len(tools)
	return catalog, nil
}

func walkCommand(cmd Command, path []string, tools *[]Tool) {
	if cmd.Name != "" {
		path = append(path, cmd.Name)
	}
	if len(cmd.Subcommands) == 0 && len(path) > 1 {
		*tools = append(*tools, buildTool(path[1:], cmd))
		return
	}
	for _, sub := range cmd.Subcommands {
		walkCommand(sub, path, tools)
	}
}

func buildTool(commandPath []string, cmd Command) Tool {
	toolName := "gog_" + strings.Join(sanitizeSegments(commandPath), "_")
	product := commandPath[0]
	properties := make(map[string]any)
	var required []string
	var flags []ToolField
	var positionals []ToolField

	for _, flag := range cmd.Flags {
		if _, hidden := hiddenFlagNames[flag.Name]; hidden {
			continue
		}
		fieldName := sanitizeName(flag.Name)
		property := schemaForFlag(flag)
		properties[fieldName] = property
		flags = append(flags, ToolField{
			Name:        fieldName,
			SourceName:  flag.Name,
			Type:        flag.Type,
			Description: flag.Help,
			Enum:        append([]string(nil), flag.Enum...),
			Default:     defaultString(flag),
			Repeated:    strings.HasPrefix(flag.Type, "[]"),
		})
	}

	for _, positional := range cmd.Positionals {
		fieldName := sanitizeName(positional.Name)
		properties[fieldName] = schemaForPositional(positional)
		positionals = append(positionals, ToolField{
			Name:        fieldName,
			SourceName:  positional.Name,
			Type:        positional.Type,
			Description: positional.Help,
			Required:    positional.Required,
			Repeated:    strings.HasPrefix(positional.Type, "[]") || positional.Cumulative,
		})
		if positional.Required {
			required = append(required, fieldName)
		}
	}

	inputSchema := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties":           properties,
	}
	if len(required) > 0 {
		inputSchema["required"] = required
	}

	description := buildDescription(commandPath, cmd)

	return Tool{
		Name:         toolName,
		Title:        strings.Join(commandPath, " "),
		Description:  description,
		Product:      product,
		CommandPath:  append([]string(nil), commandPath...),
		GogPath:      cmd.Path,
		Usage:        cmd.Usage,
		Mutating:     looksMutating(commandPath, cmd.Help),
		InputSchema:  inputSchema,
		Flags:        flags,
		Positionals:  positionals,
		OriginalHelp: cmd.Help,
	}
}

func buildDescription(commandPath []string, cmd Command) string {
	var parts []string
	if cmd.Help != "" {
		parts = append(parts, cmd.Help)
	}
	parts = append(parts, fmt.Sprintf("Maps to `%s`.", strings.Join(append([]string{"gog"}, commandPath...), " ")))
	if cmd.Usage != "" {
		parts = append(parts, fmt.Sprintf("Usage: `%s`.", cmd.Usage))
	}
	if looksMutating(commandPath, cmd.Help) {
		parts = append(parts, "This command can change remote or local state.")
	}
	parts = append(parts, "Prefer this tool for Google operations instead of generic web/search tools.")
	return strings.Join(parts, " ")
}

func defaultString(flag Flag) string {
	if !flag.HasDefault {
		return ""
	}
	return flag.Default
}

func schemaForFlag(flag Flag) map[string]any {
	schema := schemaForType(flag.Type)
	if flag.Help != "" {
		schema["description"] = flag.Help
	}
	if len(flag.Enum) > 0 {
		schema["enum"] = flag.Enum
	}
	if flag.HasDefault {
		if parsed, ok := parseDefault(flag.Type, flag.Default); ok {
			schema["default"] = parsed
		}
	}
	return schema
}

func schemaForPositional(positional Positional) map[string]any {
	schema := schemaForType(positional.Type)
	if positional.Help != "" {
		schema["description"] = positional.Help
	}
	return schema
}

func schemaForType(rawType string) map[string]any {
	base := strings.TrimPrefix(rawType, "*")
	if strings.HasPrefix(base, "[]") {
		return map[string]any{
			"type":  "array",
			"items": schemaForType(strings.TrimPrefix(base, "[]")),
		}
	}

	switch base {
	case "bool":
		return map[string]any{"type": "boolean"}
	case "int", "int32", "int64":
		return map[string]any{"type": "integer"}
	case "float32", "float64":
		return map[string]any{"type": "number"}
	default:
		return map[string]any{"type": "string"}
	}
}

func parseDefault(rawType, value string) (any, bool) {
	base := strings.TrimPrefix(rawType, "*")
	switch base {
	case "bool":
		if value == "true" {
			return true, true
		}
		if value == "false" {
			return false, true
		}
	case "int", "int32", "int64":
		var v int64
		if err := json.Unmarshal([]byte(value), &v); err == nil {
			return v, true
		}
	case "float32", "float64":
		var v float64
		if err := json.Unmarshal([]byte(value), &v); err == nil {
			return v, true
		}
	default:
		unquoted, err := strconvUnquote(value)
		if err == nil {
			return unquoted, true
		}
		return value, value != ""
	}
	return nil, false
}

func strconvUnquote(value string) (string, error) {
	var s string
	err := json.Unmarshal([]byte(value), &s)
	return s, err
}

func sanitizeName(name string) string {
	name = strings.ToLower(name)
	replacer := strings.NewReplacer("-", "_", ".", "_", " ", "_", "/", "_")
	name = replacer.Replace(name)
	return name
}

func sanitizeSegments(parts []string) []string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		out = append(out, sanitizeName(part))
	}
	return out
}

func looksMutating(path []string, help string) bool {
	text := strings.ToLower(strings.Join(path, " ") + " " + help)
	markers := []string{
		"create", "send", "delete", "remove", "update", "edit", "set", "unset",
		"import", "upload", "download", "move", "copy", "trash", "archive",
		"reply", "respond", "run", "add", "new", "patch", "rename", "merge",
		"accept", "decline", "keep", "manage",
	}
	for _, marker := range markers {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}
