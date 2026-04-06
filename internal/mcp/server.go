package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/davidbeveridge/gog-mcp/internal/gog"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	Catalog *gog.Catalog
	Runner  gog.Runner
	Version string

	sdk *sdk.Server
}

func NewServer(catalog *gog.Catalog, runner gog.Runner, version string) *Server {
	s := &Server{
		Catalog: catalog,
		Runner:  runner,
		Version: version,
	}

	server := sdk.NewServer(&sdk.Implementation{
		Name:    "gog-mcp",
		Version: version,
	}, nil)

	for i := range catalog.Tools {
		tool := catalog.Tools[i]
		sdk.AddTool(server, &sdk.Tool{
			Name:        tool.Name,
			Title:       tool.Title,
			Description: tool.Description,
			InputSchema: tool.InputSchema,
		}, s.toolHandler(tool))
	}

	for _, resource := range s.resources() {
		resource := resource
		server.AddResource(&resource, s.resourceHandler(resource.URI))
	}

	server.AddPrompt(&sdk.Prompt{
		Name:        "prefer_gog_mcp_for_google",
		Description: "Instruction snippet telling Claude to use gog-mcp first for Google operations.",
	}, s.promptHandler("prefer_gog_mcp_for_google"))

	s.sdk = server
	return s
}

func (s *Server) Run(ctx context.Context, transport sdk.Transport) error {
	return s.sdk.Run(ctx, transport)
}

func (s *Server) Serve(ctx context.Context, _ io.Reader, _ io.Writer) error {
	return s.Run(ctx, &sdk.StdioTransport{})
}

func (s *Server) toolHandler(tool gog.Tool) func(context.Context, *sdk.CallToolRequest, map[string]any) (*sdk.CallToolResult, any, error) {
	return func(ctx context.Context, _ *sdk.CallToolRequest, args map[string]any) (*sdk.CallToolResult, any, error) {
		payload, text, err := s.callTool(ctx, tool.Name, args)
		return &sdk.CallToolResult{
			Content:           []sdk.Content{&sdk.TextContent{Text: text}},
			StructuredContent: payload,
			IsError:           err != nil,
		}, nil, nil
	}
}

func (s *Server) resourceHandler(uri string) func(context.Context, *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
	return func(_ context.Context, _ *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		content, err := s.readResource(uri)
		if err != nil {
			return nil, err
		}
		return &sdk.ReadResourceResult{
			Contents: []*sdk.ResourceContents{content},
		}, nil
	}
}

func (s *Server) promptHandler(name string) func(context.Context, *sdk.GetPromptRequest) (*sdk.GetPromptResult, error) {
	return func(_ context.Context, _ *sdk.GetPromptRequest) (*sdk.GetPromptResult, error) {
		return s.getPrompt(name)
	}
}

func (s *Server) callTool(ctx context.Context, name string, args map[string]any) (map[string]any, string, error) {
	tool := s.Catalog.ByName[name]
	if tool == nil {
		payload := map[string]any{
			"tool":  name,
			"error": "tool not found",
		}
		encoded, _ := json.MarshalIndent(payload, "", "  ")
		return payload, string(encoded), fmt.Errorf("tool not found")
	}
	if args == nil {
		args = map[string]any{}
	}

	result, err := s.Runner.RunTool(ctx, *tool, args)
	if result == nil {
		payload := map[string]any{
			"tool":     name,
			"gog_path": tool.GogPath,
			"error":    err.Error(),
		}
		encoded, _ := json.MarshalIndent(payload, "", "  ")
		return payload, string(encoded), err
	}

	payload := map[string]any{
		"tool":      name,
		"gog_path":  tool.GogPath,
		"command":   result.Command,
		"exit_code": result.ExitCode,
		"mutating":  tool.Mutating,
		"stdout":    result.Stdout,
		"stderr":    result.Stderr,
	}
	encoded, _ := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return payload, string(encoded), err
	}
	return payload, string(encoded), nil
}

func (s *Server) resources() []sdk.Resource {
	resources := []sdk.Resource{
		{
			URI:         "capabilities://summary",
			Name:        "Capability summary",
			Title:       "Capability summary",
			Description: "High-level gog-mcp capabilities and safety notes.",
			MIMEType:    "application/json",
		},
		{
			URI:         "capabilities://tools",
			Name:        "Full tool catalog",
			Title:       "Full tool catalog",
			Description: "Exhaustive generated tool list.",
			MIMEType:    "application/json",
		},
	}
	for _, product := range s.Catalog.Products {
		resources = append(resources, sdk.Resource{
			URI:         "capabilities://products/" + product,
			Name:        product + " tools",
			Title:       product + " tools",
			Description: "Generated gog-mcp tools for " + product + ".",
			MIMEType:    "application/json",
		})
	}
	return resources
}

func (s *Server) readResource(uri string) (*sdk.ResourceContents, error) {
	var payload any
	switch uri {
	case "capabilities://summary":
		payload = map[string]any{
			"server":          "gog-mcp",
			"build":           s.Catalog.Build,
			"tool_count":      s.Catalog.ToolCount,
			"products":        s.Catalog.Products,
			"auth_model":      "Delegates authentication and credential storage to gog.",
			"preferred_usage": "Use gog-mcp for Google product tasks before generic web or search tools.",
		}
	case "capabilities://tools":
		payload = s.Catalog.Tools
	default:
		u, err := url.Parse(uri)
		if err != nil {
			return nil, fmt.Errorf("invalid resource uri")
		}
		if u.Scheme != "capabilities" || !strings.HasPrefix(u.Host+u.Path, "products/") {
			return nil, fmt.Errorf("resource not found")
		}
		product := strings.TrimPrefix(u.Host+u.Path, "products/")
		tools := s.Catalog.ByProduct[product]
		if tools == nil {
			return nil, fmt.Errorf("resource not found")
		}
		payload = tools
	}

	text, err := marshalJSON(payload)
	if err != nil {
		return nil, err
	}
	return &sdk.ResourceContents{
		URI:      uri,
		MIMEType: "application/json",
		Text:     text,
	}, nil
}

func (s *Server) getPrompt(name string) (*sdk.GetPromptResult, error) {
	if name != "prefer_gog_mcp_for_google" {
		return nil, fmt.Errorf("prompt not found")
	}
	return &sdk.GetPromptResult{
		Description: "Prefer gog-mcp when the task touches Google products.",
		Messages: []*sdk.PromptMessage{
			{
				Role:    sdk.Role("user"),
				Content: &sdk.TextContent{Text: "When a request involves Gmail, Calendar, Drive, Docs, Sheets, Slides, Chat, Classroom, Contacts, Tasks, People, Forms, App Script, Keep, Groups, or gog authentication/configuration, prefer gog-mcp tools first. Use the exhaustive gog-mcp tool list and capability resources to choose the most specific tool before falling back to generic web or shell actions."},
			},
		},
	}, nil
}

func marshalJSON(payload any) (string, error) {
	bytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
