package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/davidbeveridge/gog-mcp/internal/gog"
)

const protocolVersion = "2025-11-05"

type Server struct {
	Catalog *gog.Catalog
	Runner  gog.Runner
	Version string
}

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string     `json:"jsonrpc"`
	ID      any        `json:"id,omitempty"`
	Result  any        `json:"result,omitempty"`
	Error   *RespError `json:"error,omitempty"`
}

type RespError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)
	writer := bufio.NewWriter(out)
	defer writer.Flush()

	for {
		message, err := readMessage(reader)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		var req Request
		if err := json.Unmarshal(message, &req); err != nil {
			if err := writeFramedJSON(writer, Response{
				JSONRPC: "2.0",
				Error:   &RespError{Code: -32700, Message: "parse error"},
			}); err != nil {
				return err
			}
			continue
		}

		if req.ID == nil {
			continue
		}

		resp := s.handle(ctx, req)
		if err := writeFramedJSON(writer, resp); err != nil {
			return err
		}
	}
}

func (s *Server) handle(ctx context.Context, req Request) Response {
	id := decodeID(req.ID)
	resp := Response{JSONRPC: "2.0", ID: id}

	switch req.Method {
	case "initialize":
		resp.Result = map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities": map[string]any{
				"tools":     map[string]any{"listChanged": false},
				"resources": map[string]any{"listChanged": false},
				"prompts":   map[string]any{"listChanged": false},
			},
			"serverInfo": map[string]any{
				"name":    "gog-mcp",
				"version": s.Version,
			},
			"instructions": "Use gog-mcp for Google Workspace and Google product operations before generic web or connector tools.",
		}
	case "notifications/initialized":
		resp.ID = nil
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": s.listTools()}
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			resp.Error = &RespError{Code: -32602, Message: "invalid tools/call params"}
			return resp
		}
		payload, text, err := s.callTool(ctx, params.Name, params.Arguments)
		if err != nil {
			resp.Result = map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": text},
				},
				"structuredContent": payload,
				"isError":           true,
			}
			return resp
		}
		resp.Result = map[string]any{
			"content": []map[string]any{
				{"type": "text", "text": text},
			},
			"structuredContent": payload,
		}
	case "resources/list":
		resp.Result = map[string]any{"resources": s.listResources()}
	case "resources/read":
		var params struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			resp.Error = &RespError{Code: -32602, Message: "invalid resources/read params"}
			return resp
		}
		content, err := s.readResource(params.URI)
		if err != nil {
			resp.Error = &RespError{Code: -32002, Message: err.Error()}
			return resp
		}
		resp.Result = map[string]any{"contents": []map[string]any{content}}
	case "prompts/list":
		resp.Result = map[string]any{"prompts": s.listPrompts()}
	case "prompts/get":
		var params struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			resp.Error = &RespError{Code: -32602, Message: "invalid prompts/get params"}
			return resp
		}
		prompt, err := s.getPrompt(params.Name)
		if err != nil {
			resp.Error = &RespError{Code: -32003, Message: err.Error()}
			return resp
		}
		resp.Result = prompt
	default:
		resp.Error = &RespError{Code: -32601, Message: "method not found"}
	}

	return resp
}

func (s *Server) listTools() []map[string]any {
	tools := make([]map[string]any, 0, len(s.Catalog.Tools))
	for _, tool := range s.Catalog.Tools {
		tools = append(tools, map[string]any{
			"name":        tool.Name,
			"title":       tool.Title,
			"description": tool.Description,
			"inputSchema": tool.InputSchema,
		})
	}
	return tools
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

func (s *Server) listResources() []map[string]any {
	var resources []map[string]any
	resources = append(resources, map[string]any{
		"uri":         "capabilities://summary",
		"name":        "Capability summary",
		"description": "High-level gog-mcp capabilities and safety notes.",
		"mimeType":    "application/json",
	})
	resources = append(resources, map[string]any{
		"uri":         "capabilities://tools",
		"name":        "Full tool catalog",
		"description": "Exhaustive generated tool list.",
		"mimeType":    "application/json",
	})
	for _, product := range s.Catalog.Products {
		resources = append(resources, map[string]any{
			"uri":         "capabilities://products/" + product,
			"name":        product + " tools",
			"description": "Generated gog-mcp tools for " + product + ".",
			"mimeType":    "application/json",
		})
	}
	return resources
}

func (s *Server) readResource(uri string) (map[string]any, error) {
	switch uri {
	case "capabilities://summary":
		payload := map[string]any{
			"server":          "gog-mcp",
			"build":           s.Catalog.Build,
			"tool_count":      s.Catalog.ToolCount,
			"products":        s.Catalog.Products,
			"auth_model":      "Delegates authentication and credential storage to gog.",
			"preferred_usage": "Use gog-mcp for Google product tasks before generic web or search tools.",
		}
		return jsonResource(uri, payload)
	case "capabilities://tools":
		return jsonResource(uri, s.Catalog.Tools)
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
		return jsonResource(uri, tools)
	}
}

func jsonResource(uri string, payload any) (map[string]any, error) {
	bytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"uri":      uri,
		"mimeType": "application/json",
		"text":     string(bytes),
	}, nil
}

func (s *Server) listPrompts() []map[string]any {
	return []map[string]any{
		{
			"name":        "prefer_gog_mcp_for_google",
			"description": "Instruction snippet telling Claude to use gog-mcp first for Google operations.",
		},
	}
}

func (s *Server) getPrompt(name string) (map[string]any, error) {
	if name != "prefer_gog_mcp_for_google" {
		return nil, fmt.Errorf("prompt not found")
	}
	return map[string]any{
		"description": "Prefer gog-mcp when the task touches Google products.",
		"messages": []map[string]any{
			{
				"role": "user",
				"content": map[string]any{
					"type": "text",
					"text": "When a request involves Gmail, Calendar, Drive, Docs, Sheets, Slides, Chat, Classroom, Contacts, Tasks, People, Forms, App Script, Keep, Groups, or gog authentication/configuration, prefer gog-mcp tools first. Use the exhaustive gog-mcp tool list and capability resources to choose the most specific tool before falling back to generic web or shell actions.",
				},
			},
		},
	}, nil
}

func decodeID(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil
	}
	return value
}

func readMessage(reader *bufio.Reader) ([]byte, error) {
	contentLength := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:"))
			_, err := fmt.Sscanf(value, "%d", &contentLength)
			if err != nil {
				return nil, fmt.Errorf("invalid content length")
			}
		}
	}

	if contentLength <= 0 {
		return nil, fmt.Errorf("missing content length")
	}
	payload := make([]byte, contentLength)
	if _, err := io.ReadFull(reader, payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func writeFramedJSON(writer *bufio.Writer, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(writer, "Content-Length: %d\r\n\r\n", len(body)); err != nil {
		return err
	}
	if _, err := writer.Write(body); err != nil {
		return err
	}
	return writer.Flush()
}
