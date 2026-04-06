package gog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

type Runner struct {
	Path string
}

type ExecutionResult struct {
	Command  []string `json:"command"`
	ExitCode int      `json:"exit_code"`
	Stdout   any      `json:"stdout,omitempty"`
	Stderr   string   `json:"stderr,omitempty"`
}

func (r Runner) RunTool(ctx context.Context, tool Tool, args map[string]any) (*ExecutionResult, error) {
	argv, err := buildArgv(tool, args)
	if err != nil {
		return nil, err
	}

	baseArgs := append([]string{}, argv...)
	baseArgs = append(baseArgs, "--json", "--results-only")

	cmd := exec.CommandContext(ctx, r.Path, baseArgs...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()

	result := &ExecutionResult{
		Command: append([]string{r.Path}, baseArgs...),
		Stderr:  strings.TrimSpace(stderr.String()),
	}
	if err == nil {
		result.Stdout = decodeOutput(stdout.Bytes())
		return result, nil
	}

	exitCode := 1
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		exitCode = exitErr.ExitCode()
	}
	result.ExitCode = exitCode
	return result, fmt.Errorf("gog command failed with exit code %d", exitCode)
}

func decodeOutput(raw []byte) any {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return map[string]any{}
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err == nil {
		return decoded
	}
	return string(raw)
}

func buildArgv(tool Tool, args map[string]any) ([]string, error) {
	argv := append([]string{}, tool.CommandPath...)

	flagByName := make(map[string]ToolField, len(tool.Flags))
	for _, flag := range tool.Flags {
		flagByName[flag.Name] = flag
	}

	keys := make([]string, 0, len(args))
	for key := range args {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	seenPositionals := make(map[string]struct{}, len(tool.Positionals))
	for _, positional := range tool.Positionals {
		value, ok := args[positional.Name]
		if !ok {
			continue
		}
		if err := appendPositional(&argv, positional, value); err != nil {
			return nil, fmt.Errorf("%s: %w", positional.Name, err)
		}
		seenPositionals[positional.Name] = struct{}{}
	}

	for _, key := range keys {
		if _, isPositional := seenPositionals[key]; isPositional {
			continue
		}
		flag, ok := flagByName[key]
		if !ok {
			return nil, fmt.Errorf("unknown argument: %s", key)
		}
		if err := appendFlag(&argv, flag, args[key]); err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
	}

	return argv, nil
}

func appendPositional(argv *[]string, field ToolField, value any) error {
	values, err := normalizeValues(field.Type, value)
	if err != nil {
		return err
	}
	*argv = append(*argv, values...)
	return nil
}

func appendFlag(argv *[]string, field ToolField, value any) error {
	values, err := normalizeValues(field.Type, value)
	if err != nil {
		return err
	}
	flagName := "--" + field.SourceName
	if strings.HasPrefix(field.Type, "[]") {
		for _, item := range values {
			*argv = append(*argv, flagName, item)
		}
		return nil
	}
	if field.Type == "bool" || field.Type == "*bool" {
		*argv = append(*argv, flagName+"="+values[0])
		return nil
	}
	*argv = append(*argv, flagName+"="+values[0])
	return nil
}

func normalizeValues(rawType string, value any) ([]string, error) {
	base := strings.TrimPrefix(rawType, "*")
	if strings.HasPrefix(base, "[]") {
		itemType := strings.TrimPrefix(base, "[]")
		items, ok := value.([]any)
		if ok {
			out := make([]string, 0, len(items))
			for _, item := range items {
				normalized, err := normalizeScalar(itemType, item)
				if err != nil {
					return nil, err
				}
				out = append(out, normalized)
			}
			return out, nil
		}
		stringItems, ok := value.([]string)
		if ok {
			out := make([]string, 0, len(stringItems))
			for _, item := range stringItems {
				normalized, err := normalizeScalar(itemType, item)
				if err != nil {
					return nil, err
				}
				out = append(out, normalized)
			}
			return out, nil
		}
		return nil, fmt.Errorf("expected array")
	}

	normalized, err := normalizeScalar(base, value)
	if err != nil {
		return nil, err
	}
	return []string{normalized}, nil
}

func normalizeScalar(rawType string, value any) (string, error) {
	switch rawType {
	case "bool":
		b, ok := value.(bool)
		if !ok {
			return "", fmt.Errorf("expected boolean")
		}
		return strconv.FormatBool(b), nil
	case "int", "int32", "int64":
		switch v := value.(type) {
		case float64:
			return strconv.FormatInt(int64(v), 10), nil
		case int:
			return strconv.Itoa(v), nil
		case int64:
			return strconv.FormatInt(v, 10), nil
		default:
			return "", fmt.Errorf("expected integer")
		}
	case "float32", "float64":
		switch v := value.(type) {
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64), nil
		case float32:
			return strconv.FormatFloat(float64(v), 'f', -1, 32), nil
		default:
			return "", fmt.Errorf("expected number")
		}
	default:
		s, ok := value.(string)
		if !ok {
			return "", fmt.Errorf("expected string")
		}
		return s, nil
	}
}
