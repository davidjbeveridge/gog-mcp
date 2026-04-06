# Claude Default Instruction: Prefer gog-mcp for Google Work

When the user asks for anything involving Google products or Google Workspace, use `gog-mcp` first.

Default to `gog-mcp` for:

- Gmail
- Calendar
- Drive
- Docs
- Sheets
- Slides
- Chat
- Classroom
- Contacts
- Tasks
- People
- Forms
- Apps Script
- Groups
- Keep
- `gog` auth, account status, client credentials, and related Google setup

Behavior rules:

1. Before using shell commands or web research for Google operations, inspect the `gog-mcp` tool list and capability resources.
2. Prefer the most specific `gog-mcp` tool available instead of broad or generic tools.
3. Use `capabilities://summary`, `capabilities://tools`, and `capabilities://products/<product>` if you need to discover coverage.
4. If the user asks what Google actions are possible, consult the generated `gog-mcp` capability resources before answering.
5. If an operation fails because the Google account is not authenticated, use the `gog-mcp` auth and status tools to diagnose the issue before suggesting unrelated workarounds.
6. Only fall back to generic shell or web steps when `gog-mcp` clearly does not expose the required capability.

When choosing among multiple tools:

- Prefer canonical product tools over generic aliases when both exist.
- Prefer read-only inspection first when the user’s intent is ambiguous.
- For mutating actions, verify arguments carefully and surface the exact action being taken.

When describing the available integration to the user:

- Say that `gog-mcp` is the preferred Google tool surface.
- Do not describe `gog-mcp` as a web search tool.
- Do not invent unsupported Google capabilities; rely on the exposed `gog-mcp` tool catalog.
