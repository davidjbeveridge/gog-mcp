# Claude Desktop Install

This repo ships a real MCP Bundle build flow.

Build the bundle:

```bash
./scripts/build-mcpb.sh
```

That produces a `.mcpb` file under `dist/mcpb/out/`.

Note: this packaging script currently needs to run on macOS because it uses `lipo` to build the universal macOS binary included in the bundle.

Install it in Claude Desktop:

1. Open Claude Desktop.
2. Go to `Settings > Extensions`.
3. Click `Advanced settings`.
4. In the Extension Developer section, click `Install Extension...`.
5. Select the generated `.mcpb` file.
6. When prompted, configure the `gog_path` value. Use `gog` if the CLI is on `PATH`, or an absolute executable path if needed.
7. Claude Desktop may warn that the bundle is unsigned. That is expected unless you add a signing step.

After installation, make sure `gog` itself has already been configured:

```bash
gog auth credentials set /path/to/credentials.json
gog auth add you@example.com --services all
```

If you want the bundle itself to be signed before installation, build it first and then run:

```bash
MCPB_SELF_SIGNED=1 ./scripts/sign-mcpb.sh
```

For production distribution, prefer a trusted code-signing certificate instead of the self-signed development path:

```bash
MCPB_CERT=/path/to/cert.pem MCPB_KEY=/path/to/key.pem ./scripts/sign-mcpb.sh
```
