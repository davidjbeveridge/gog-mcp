package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"

	"github.com/davidbeveridge/gog-mcp/internal/gog"
	"github.com/davidbeveridge/gog-mcp/internal/mcp"
)

var version = "dev"

func main() {
	var exportManifest string
	var printManifest bool
	var checkSetup bool
	var gogPath string

	flag.StringVar(&exportManifest, "export-manifest", "", "write generated tool manifest to this file")
	flag.BoolVar(&printManifest, "print-manifest", false, "print generated tool manifest to stdout")
	flag.BoolVar(&checkSetup, "check-setup", false, "verify gog is installed and report auth status")
	flag.StringVar(&gogPath, "gog-path", "gog", "path to the gog executable")
	flag.Parse()

	ctx := context.Background()

	if checkSetup {
		if err := runSetupCheck(ctx, gogPath); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		return
	}

	doc, err := gog.LoadSchema(ctx, gogPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	catalog, err := gog.BuildCatalog(doc)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	if exportManifest != "" || printManifest {
		payload, err := json.MarshalIndent(catalog, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		if exportManifest != "" {
			if err := os.WriteFile(exportManifest, payload, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				os.Exit(1)
			}
		}
		if printManifest {
			fmt.Println(string(payload))
		}
		return
	}

	server := &mcp.Server{
		Catalog: catalog,
		Runner:  gog.Runner{Path: gogPath},
		Version: version,
	}

	if err := server.Serve(ctx, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func runSetupCheck(ctx context.Context, gogPath string) error {
	if _, err := exec.LookPath(gogPath); err != nil {
		return fmt.Errorf("gog not found on PATH: %w", err)
	}

	cmd := exec.CommandContext(ctx, gogPath, "version")
	versionOut, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("gog version failed: %s", string(versionOut))
	}

	statusCmd := exec.CommandContext(ctx, gogPath, "auth", "status", "--json", "--results-only")
	statusOut, err := statusCmd.CombinedOutput()
	result := map[string]any{
		"gog_path":    gogPath,
		"gog_version": stringTrim(versionOut),
	}
	if err != nil {
		result["auth_status_error"] = stringTrim(statusOut)
	} else {
		var status any
		if json.Unmarshal(statusOut, &status) == nil {
			result["auth_status"] = status
		} else {
			result["auth_status"] = stringTrim(statusOut)
		}
	}

	encoded, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(encoded))
	return nil
}

func stringTrim(in []byte) string {
	return string(bytes.TrimSpace(in))
}
