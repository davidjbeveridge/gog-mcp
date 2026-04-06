# gog-mcp

`gog-mcp` is a stdio MCP server that exposes the `gog` CLI as an exhaustive generated MCP tool catalog. It does not reimplement Google APIs. It delegates execution, authentication, scopes, and credential storage to `gog`.

The checked-in manifest currently reflects `280` generated tools from `gog v0.11.0`, including product commands, top-level aliases, and admin/helper commands.

## Human Quick Start

### What this is

Install `gog-mcp` when you want Claude or another MCP-capable agent to use `gog` as the default tool surface for Google products such as Gmail, Calendar, Drive, Docs, Sheets, Slides, Chat, Classroom, Contacts, Tasks, People, Forms, Apps Script, Groups, and Keep.

### Supported baseline

- `gog` `v0.11.0` or newer
- Go `1.25+` if building from source
- Any MCP client that can launch a stdio server
- Node.js and `npx` if you want to build a Claude Desktop `.mcpb` bundle
- `openssl` if you want to generate a self-signed development signing certificate for `.mcpb`

### Fast path

```bash
go build -o ./bin/gog-mcp ./cmd/gog-mcp
gog version
gog auth credentials set /path/to/credentials.json --client personal
gog auth add you@example.com --client personal --services all
./bin/gog-mcp --check-setup
```

If `--check-setup` prints valid `gog_version` and `auth_status`, the server is ready to register with an MCP client.

### 1. Install `gog`

Install `gog` first and confirm it works:

```bash
gog version
```

`gog-mcp` depends on `gog schema --json` at startup. If your installed `gog` lacks that command or returns incompatible output, `gog-mcp` will not start.

### 2. Create a Google OAuth client for `gog`

1. In Google Cloud Console, create or choose a project.
2. Enable the Google APIs you plan to use.
3. Configure the OAuth consent screen for your account type.
4. Create an OAuth client for a desktop application.
5. Download the OAuth client JSON.

Important: the OAuth client itself does not pre-bind the Google scopes. `gog` requests scopes during login. Use `gog auth add --services ...` to choose the service set, or `gog auth add --services all` for broad coverage.

### 3. Register the OAuth client with `gog`

Store the downloaded desktop OAuth client JSON inside `gog` first. Give it a stable local name with `--client`; that same name is what you pass later to `gog auth add`.

```bash
gog auth credentials set /path/to/credentials.json --client personal
```

Example using a local secrets file:

```bash
gog auth credentials set ~/.secrets/google-cloud-oauth-client-id.json --client personal
```

Useful checks:

```bash
gog auth credentials list --json --results-only
gog auth services --markdown
```

### 4. Authenticate the Google account

Broad access:

```bash
gog auth add you@example.com --client personal --services all
```

More limited read-only example:

```bash
gog auth add you@example.com --client personal --services gmail,calendar,drive,docs,slides,sheets --readonly
```

Verify:

```bash
gog auth status --json --results-only
./bin/gog-mcp --check-setup
```

Practical notes:

- `gog auth credentials set` stores the OAuth client JSON; it does not log you in.
- `gog auth add` is the step that opens the browser and stores the refresh token for a specific Google account.
- Use the same `--client` name on both commands so `gog` knows which stored OAuth client to use for login.
- If you omit `--client`, `gog` falls back to its default client selection rules, which is less explicit and easier to misconfigure when you have more than one client stored.

### 5. Register the MCP server

Use the built binary as a stdio MCP server:

```json
{
  "command": "/absolute/path/to/gog-mcp/bin/gog-mcp",
  "args": [],
  "env": {
    "PATH": "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin"
  }
}
```

Current support boundary:

- Claude Code: supported via normal stdio MCP configuration
- Other stdio MCP clients: supported if they can launch a local binary
- Claude Desktop: supported through the generated `.mcpb` bundle built by `./scripts/build-mcpb.sh`

For Claude Code, the fastest install path is:

```bash
claude mcp add --transport stdio gog-mcp -- /absolute/path/to/gog-mcp/bin/gog-mcp
```

For Claude Desktop, build the bundle and install it from the Extensions UI:

```bash
./scripts/build-mcpb.sh
```

Then follow [docs/claude-desktop-install.md](/Users/davidbeveridge/src/gog_mcp/docs/claude-desktop-install.md).

### 6. Install the Claude instruction artifact

Use [claude/gog-google-default.md](/Users/davidbeveridge/src/gog_mcp/claude/gog-google-default.md) as the default instruction or skill text for Claude. It tells Claude to prefer `gog-mcp` for Google-related work and to choose the most specific `gog-mcp` tool available.

If you want a shorter snippet for Claude Code or repo instructions, use [claude/claude-code-snippet.md](/Users/davidbeveridge/src/gog_mcp/claude/claude-code-snippet.md).

## Robot Setup

### Purpose

`gog-mcp` starts as a stdio MCP server, loads the live `gog schema --json` document at startup, converts each leaf command into one MCP tool, and executes the selected tool by shelling out to `gog`.

### Runtime requirements

- `gog` must be installed and available on `PATH`, or you must launch `gog-mcp` with `--gog-path /absolute/path/to/gog`
- `gog` must already have OAuth client credentials configured
- The target Google account must already be authenticated through `gog auth add`
- The client launching the MCP must support stdio MCP servers

### Build

```bash
go build -o ./bin/gog-mcp ./cmd/gog-mcp
```

### Release artifacts

Build local release archives:

```bash
./scripts/build-release.sh
```

That produces versioned archives plus `checksums.txt` under `dist/releases/`.

Current targets:

- `darwin/amd64`
- `darwin/arm64`
- `linux/amd64`
- `linux/arm64`
- `windows/amd64`

The script injects the server version with Go `-ldflags` and names artifacts as `gog-mcp_<version>_<os>_<arch>`.

To override the version:

```bash
VERSION=1.2.3 ./scripts/build-release.sh
```

### Claude Desktop MCPB bundle

Build a Claude Desktop-installable bundle:

```bash
./scripts/build-mcpb.sh
```

That script:

- builds a universal macOS binary
- builds a Windows binary
- generates a `manifest.json` for MCPB `0.3`
- validates the manifest with `@anthropic-ai/mcpb`
- packs a `.mcpb` file under `dist/mcpb/out/`

Current limitation: `./scripts/build-mcpb.sh` must be run on macOS because it uses `lipo` to create the universal macOS binary included in the bundle.

Use `VERSION=1.2.3 ./scripts/build-mcpb.sh` to stamp a release version into the bundle manifest.

### MCPB signing

Sign an existing bundle with a certificate and key:

```bash
MCPB_CERT=/path/to/cert.pem MCPB_KEY=/path/to/key.pem ./scripts/sign-mcpb.sh
```

Or generate and use a self-signed development certificate:

```bash
MCPB_SELF_SIGNED=1 ./scripts/sign-mcpb.sh
```

The signing script:

- signs the newest unsigned bundle in `dist/mcpb/out/` by default
- writes a sibling `*-signed.mcpb` file
- attempts `mcpb verify` after signing

Current `mcpb` behavior note:

- with `@anthropic-ai/mcpb 2.1.2`, self-signed or otherwise untrusted certs are treated as unsigned by `mcpb verify`, even after `mcpb sign` reports success
- this is due to certificate-chain trust validation in the verifier
- for a clean verified result, use a trusted code-signing certificate or import the signer into the local trust store used for code-signing validation

### Launch contract

- Default mode: MCP stdio server on stdin/stdout
- Utility modes:
  - `--check-setup`: print `gog` version plus current auth status JSON
  - `--print-manifest`: print the generated catalog manifest JSON
  - `--export-manifest /path/to/file.json`: write the generated catalog manifest JSON
  - `--gog-path /path/to/gog`: override executable path

### Tool generation rules

- Source of truth: `gog schema --json`
- One MCP tool is generated for each leaf command in the schema
- Tool name format: `gog_<canonical_command_path>`
- Alias notation is ignored for naming; canonical `name` fields drive the generated path
- Top-level aliases and helper/admin commands are intentionally included if they exist in the `gog` schema
- Hidden transport-only flags are suppressed from MCP input:
  - `help`
  - `version`
  - `color`
  - `json`
  - `plain`
  - `results-only`
- All other schema flags and positionals are exposed as MCP inputs
- Field names are normalized by replacing dashes and separators with underscores

### Execution rules

- Every tool call is translated to `gog <command...> ...args --json --results-only`
- MCP tool responses include:
  - human-readable JSON text in `content`
  - machine-readable JSON in `structuredContent`
  - `isError: true` on command failures
- Command failures return:
  - attempted command argv
  - exit code when available
  - stderr
- Authentication remains external to the MCP. The server never opens its own OAuth flow.

### Recommended verification

```bash
gog version
gog auth credentials list --json --results-only
gog auth status --json --results-only
./bin/gog-mcp --check-setup
./bin/gog-mcp --print-manifest | jq '.tool_count'
```

Expected baseline today:

- `tool_count` should be `280` against `gog v0.11.0`
- the manifest should include product families plus aliases/admin surfaces such as `send`, `search`, `open`, `login`, `logout`, `config`, `time`, and `agent`

### Guided human setup flow

Use this sequence if the human has not configured `gog` yet:

1. Ask the human to create a Google desktop OAuth client in Google Cloud Console.
2. Ask the human to download the OAuth client JSON.
3. Store it in `gog`:

```bash
gog auth credentials set /path/to/credentials.json
```

4. Show the supported service bundles:

```bash
gog auth services --markdown
```

5. Authenticate with the desired scope set:

```bash
gog auth add you@example.com --services all
```

6. Confirm the account is usable:

```bash
gog auth status --json --results-only
```

7. Launch or register `gog-mcp` with the client.

### Example MCP registration

```json
{
  "mcpServers": {
    "gog-mcp": {
      "command": "/absolute/path/to/gog-mcp/bin/gog-mcp",
      "args": [],
      "env": {
        "PATH": "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin"
      }
    }
  }
}
```

For Claude Code, the equivalent CLI install is:

```bash
claude mcp add --transport stdio gog-mcp -- /absolute/path/to/gog-mcp/bin/gog-mcp
```

### Claude artifacts

- [claude/gog-google-default.md](/Users/davidbeveridge/src/gog_mcp/claude/gog-google-default.md): long-form Claude default instruction
- [claude/claude-code-snippet.md](/Users/davidbeveridge/src/gog_mcp/claude/claude-code-snippet.md): short Claude Code snippet
- [docs/claude-desktop-install.md](/Users/davidbeveridge/src/gog_mcp/docs/claude-desktop-install.md): Claude Desktop bundle install steps

### Generated manifest

The real-schema generated manifest is checked in at [docs/tool-manifest.json](/Users/davidbeveridge/src/gog_mcp/docs/tool-manifest.json). Regenerate it with:

```bash
./bin/gog-mcp --export-manifest ./docs/tool-manifest.json
```

### Troubleshooting

- `gog not found on PATH`
  - Install `gog` or launch `gog-mcp --gog-path /absolute/path/to/gog`
- `gog-mcp` fails on startup
  - Run `gog schema --json`
  - Confirm your installed `gog` version is supported
- `auth status` shows no account or no credentials
  - Run `gog auth credentials set ...` and `gog auth add ...`
- Tool catalog is missing commands you expected
  - Check `gog schema --json`
  - Check whether `gog` itself is restricted with `--enable-commands`
- Claude client starts the server but shows no tools
  - Verify the binary launches directly
  - Check that stdin/stdout is reserved for MCP traffic
  - Run `./bin/gog-mcp --print-manifest` to confirm schema loading succeeds
