package gog

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

type SchemaDocument struct {
	SchemaVersion int     `json:"schema_version"`
	Build         string  `json:"build"`
	Command       Command `json:"command"`
}

type Command struct {
	Type        string       `json:"type"`
	Name        string       `json:"name"`
	Aliases     []string     `json:"aliases,omitempty"`
	Help        string       `json:"help,omitempty"`
	Path        string       `json:"path"`
	Usage       string       `json:"usage,omitempty"`
	Flags       []Flag       `json:"flags,omitempty"`
	Positionals []Positional `json:"positionals,omitempty"`
	Subcommands []Command    `json:"subcommands,omitempty"`
}

type Flag struct {
	Name        string   `json:"name"`
	Aliases     []string `json:"aliases,omitempty"`
	Short       string   `json:"short,omitempty"`
	Help        string   `json:"help,omitempty"`
	Type        string   `json:"type"`
	Placeholder string   `json:"placeholder,omitempty"`
	Default     string   `json:"default,omitempty"`
	HasDefault  bool     `json:"has_default,omitempty"`
	Enum        []string `json:"enum,omitempty"`
}

type Positional struct {
	Name       string `json:"name"`
	Help       string `json:"help,omitempty"`
	Type       string `json:"type"`
	Required   bool   `json:"required,omitempty"`
	Cumulative bool   `json:"cumulative,omitempty"`
}

func LoadSchema(ctx context.Context, gogPath string) (*SchemaDocument, error) {
	cmd := exec.CommandContext(ctx, gogPath, "schema", "--json")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("load gog schema: %w", err)
	}

	var doc SchemaDocument
	if err := json.Unmarshal(output, &doc); err != nil {
		return nil, fmt.Errorf("decode gog schema: %w", err)
	}
	return &doc, nil
}
