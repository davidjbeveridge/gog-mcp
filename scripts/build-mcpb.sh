#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUNDLE_ROOT="${ROOT_DIR}/dist/mcpb/gog-mcp"
SERVER_DIR="${BUNDLE_ROOT}/server"
OUTPUT_DIR="${ROOT_DIR}/dist/mcpb/out"

resolve_version() {
  if [[ -n "${VERSION:-}" ]]; then
    printf '%s' "${VERSION#v}"
    return
  fi

  if git -C "${ROOT_DIR}" describe --tags --exact-match >/dev/null 2>&1; then
    git -C "${ROOT_DIR}" describe --tags --exact-match | sed 's/^v//'
    return
  fi

  local sha
  sha="$(git -C "${ROOT_DIR}" rev-parse --short HEAD 2>/dev/null || printf 'dev')"
  printf '0.0.0-dev+%s' "${sha}"
}

VERSION_VALUE="$(resolve_version)"

rm -rf "${BUNDLE_ROOT}" "${OUTPUT_DIR}"
mkdir -p "${SERVER_DIR}" "${OUTPUT_DIR}"

if ! command -v lipo >/dev/null 2>&1; then
  echo "lipo is required to create the macOS universal binary for the MCPB bundle" >&2
  exit 1
fi

echo "Building macOS universal binary"
GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags="-s -w -X main.version=${VERSION_VALUE}" \
  -o "${SERVER_DIR}/gog-mcp-darwin-amd64" ./cmd/gog-mcp
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 \
  go build -trimpath -ldflags="-s -w -X main.version=${VERSION_VALUE}" \
  -o "${SERVER_DIR}/gog-mcp-darwin-arm64" ./cmd/gog-mcp
lipo -create -output "${SERVER_DIR}/gog-mcp" \
  "${SERVER_DIR}/gog-mcp-darwin-amd64" \
  "${SERVER_DIR}/gog-mcp-darwin-arm64"
rm -f "${SERVER_DIR}/gog-mcp-darwin-amd64" "${SERVER_DIR}/gog-mcp-darwin-arm64"

echo "Building Windows binary"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags="-s -w -X main.version=${VERSION_VALUE}" \
  -o "${SERVER_DIR}/gog-mcp.exe" ./cmd/gog-mcp

cat > "${BUNDLE_ROOT}/manifest.json" <<EOF
{
  "manifest_version": "0.3",
  "name": "gog-mcp",
  "display_name": "gog-mcp",
  "version": "${VERSION_VALUE}",
  "description": "Google product MCP server powered by gog.",
  "long_description": "gog-mcp exposes the gog CLI as a generated MCP tool catalog for Google products and gog auth/config flows. This bundle packages the gog-mcp server for Claude Desktop. gog itself must still be installed and authenticated separately.",
  "author": {
    "name": "David Beveridge"
  },
  "server": {
    "type": "binary",
    "entry_point": "server/gog-mcp",
    "mcp_config": {
      "command": "\${__dirname}/server/gog-mcp",
      "args": [
        "--gog-path",
        "\${user_config.gog_path}"
      ],
      "env": {},
      "platform_overrides": {
        "win32": {
          "command": "\${__dirname}/server/gog-mcp.exe"
        }
      }
    }
  },
  "tools_generated": true,
  "prompts_generated": true,
  "keywords": [
    "google",
    "gmail",
    "calendar",
    "drive",
    "workspace",
    "mcp",
    "gog"
  ],
  "compatibility": {
    "platforms": [
      "darwin",
      "win32"
    ]
  },
  "user_config": {
    "gog_path": {
      "type": "string",
      "title": "Path to gog executable",
      "description": "Command name or absolute path for the gog CLI. Use gog if it is already on PATH.",
      "required": false,
      "default": "gog"
    }
  }
}
EOF

npx -y @anthropic-ai/mcpb validate "${BUNDLE_ROOT}/manifest.json"

OUTPUT_FILE="${OUTPUT_DIR}/gog-mcp-${VERSION_VALUE}.mcpb"
npx -y @anthropic-ai/mcpb pack "${BUNDLE_ROOT}" "${OUTPUT_FILE}"
npx -y @anthropic-ai/mcpb info "${OUTPUT_FILE}"

echo "MCPB bundle written to ${OUTPUT_FILE}"
