# mcp-check

[![CI](https://github.com/ivaldesb/mcp-check/actions/workflows/ci.yml/badge.svg)](https://github.com/ivaldesb/mcp-check/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ivaldesb/mcp-check)](https://github.com/ivaldesb/mcp-check/releases/latest)
[![GitHub Marketplace](https://img.shields.io/badge/Marketplace-MCP%20Check%20CI-blue?logo=github)](https://github.com/marketplace/actions/mcp-check-ci)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**Languages:** English | [Español](README.es.md)

A zero-dependency Go CLI for **contract testing, schema validation, stdout-pollution detection, token-budget auditing, and safe fuzzing** of MCP (Model Context Protocol) servers over `stdio` and Streamable HTTP.

## Install / Build

```bash
# Quick install (Linux/macOS, no Go required; verifies SHA256 checksums.txt)
curl -fsSL https://raw.githubusercontent.com/ivaldesb/mcp-check/main/install.sh | sh

# Or via Go
go install github.com/ivaldesb/mcp-check/cmd/mcp-check@latest

# Or build from source
go build -o bin/mcp-check ./cmd/mcp-check
```

## Sample Output

```text
mcp-check report
  server:    my-mcp-server 1.0.0
  transport: stdio
  protocol:  2024-11-05
  tools:     2 (~106 estimated tokens)
  resources: 1
  duration:  1ms

Top tools by estimated token cost:
  - get_weather                  ~54 tokens (214 bytes)
  - list_items                   ~52 tokens (207 bytes)

Findings (1):
  [LOW     ] MCP012 [tool: get_weather]: property "city" is missing a description
             hint: Describe each parameter to improve LLM tool-calling accuracy.

Result: PASS
```

## Why `mcp-check` vs. MCP Inspector?

- **MCP Inspector** (`@modelcontextprotocol/inspector`) is an interactive Node.js UI built for manual debugging.
- **`mcp-check`** is a headless, zero-dependency Go binary built as a **deterministic CI gate**: exit codes (`0`/`1`/`2`), `SARIF`/`JSON`/`JUnit XML` output, `stdout`-pollution and clean-exit checks, and safe fuzzing gated by `readOnlyHint`.
- On `initialize`, `mcp-check` defaults to `protocolVersion: 2024-11-05` for `stdio` and `2025-03-26` for Streamable HTTP (overridable via `--protocol-version`).

## How It Works

`mcp-check` runs a 3-stage validation pipeline and integrates cleanly into CI via standard exit codes (`0`/`1`/`2`), `--format json`, `--format sarif`, and `--format junit`:

1. **Transport & handshake (`MCP001`–`MCP006`):** Launches the server (`stdio` or Streamable HTTP), verifies `initialize`, `tools/list`, `resources/list`, and `prompts/list`, catches SDK startup crashes (with the last `stderr` line), `stdout` pollution, and processes that hang on EOF.
2. **Schemas, security & tokens (`MCP010`–`MCP021`):** Validates JSON Schema compatibility (required keys, `array.items`, top-level combinators), scans metadata for invisible Unicode and tool-poisoning patterns, and estimates tool-schema token cost.
3. **Optional safe fuzzing (`MCP030`–`MCP032`):** With `--fuzz`, probes only tools marked `annotations.readOnlyHint=true` to catch crashes or leaked stack traces.

## Usage

Pass the server command either after `--` or via `--cmd`:

```bash
# Positional args after --
mcp-check -- node dist/index.js

# Command string
mcp-check --cmd "python3 server.py"

# Streamable HTTP server with custom header
mcp-check --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"

# With safe fuzzing probes (readOnlyHint=true only by default) and SARIF output
mcp-check --fuzz --format sarif --output mcp-check.sarif -- node dist/index.js

# JUnit XML for CI test reports
mcp-check --format junit --fail-on medium --output mcp-check.xml -- node dist/index.js
```

## Flags

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--cmd` | `""` | Command string to launch the MCP stdio server (alternative to `-- <args...>`) |
| `--config` | `""` | Path to `.mcpcheck.json` config file (auto-loads `.mcpcheck.json` if present) |
| `--output`, `-o` | `""` | Write report to file path instead of `stdout` |
| `--url` | `""` | MCP Streamable HTTP endpoint URL (alternative to stdio command) |
| `--header` | `[]` | Repeatable HTTP header in `"Key: Value"` format (used with `--url`) |
| `--protocol-version` | auto | MCP `protocolVersion` sent in `initialize` (`2024-11-05` stdio, `2025-03-26` HTTP) |
| `--ignore` | `""` | Comma-separated rule IDs to suppress (e.g. `MCP012,MCP020`) |
| `--fail-on` | `high` | Minimum severity that exits with code `1` (`critical`, `high`, `medium`, `low`) |
| `--timeout` | `10s` | Per-request JSON-RPC timeout |
| `--max-tokens` | `4000` | Total estimated tool-schema token budget |
| `--tool-max-tokens` | `800` | Per-tool estimated token warning threshold |
| `--tool-description-max-chars` | `500` | Per-tool description character warning threshold (`MCP018`) |
| `--format` | `text` | Output format: `text`, `json`, `sarif`, or `junit` |
| `--lang` | `en` | Output language for text reports: `en` or `es` (env: `MCP_CHECK_LANG`) |
| `--quiet`, `-q` | `false` | Print only findings and final pass/fail result |
| `--no-color` | `true` | CLI-convention no-op (output is always plain ANSI-free text; respects `NO_COLOR`) |
| `--fuzz` | `false` | Enable safe `tools/call` fuzzing probes (`readOnlyHint=true` only by default) |
| `--fuzz-tools` | `""` | Comma-separated list of tool names to fuzz |
| `--fuzz-unsafe` | `false` | Allow fuzzing tools without `readOnlyHint=true` (including destructive tools) |
| `--version` | `false` | Print version and exit |

## Exit Codes

- `0` — Passed (no findings at or above `--fail-on`)
- `1` — Failed (one or more findings at or above `--fail-on`)
- `2` — CLI usage error, failed to launch server, or failed to write report

## Rules

| Rule | Severity | Description |
| :--- | :--- | :--- |
| `MCP001` | `critical` | `initialize` failed, timed out, returned an RPC error, or omitted required fields |
| `MCP002` | `high` | Non-JSON lines written to `stdout` (breaks JSON-RPC framing; log to `stderr` instead) |
| `MCP003` | `medium` | Server did not exit cleanly within 2s after `stdin` closed |
| `MCP004` | `critical` | `tools/list` failed or returned a malformed payload |
| `MCP005` | `high` | `resources/list` failed or returned a malformed payload (when capability advertised) |
| `MCP006` | `high` | `prompts/list` failed or returned a malformed payload (when capability advertised) |
| `MCP010` | `critical`/`high` | Duplicate tool name, missing/non-object `inputSchema`, or `required` key missing from `properties` |
| `MCP011` | `medium` | Top-level `oneOf`/`anyOf`/`allOf`/`not`, unresolved `$ref`, or property with missing/invalid `type` |
| `MCP012` | `low` | Empty/terse description on tool, property, resource, or prompt |
| `MCP013` | `high` | Tool name does not match `^[a-zA-Z0-9_-]{1,64}$` |
| `MCP014` | `high` | Resource missing required `uri`/`name` or duplicate `uri` |
| `MCP015` | `high` | Prompt missing required `name`, duplicate `name`, or argument missing `name` |
| `MCP016` | `high` | Array property missing a valid `items` schema |
| `MCP017` | `critical`/`high` | Defensive metadata hygiene (static lint, not a prompt-injection firewall): invisible/bidi Unicode (`critical`) or suspicious instruction-override pattern (`high`) |
| `MCP018` | `low` | Tool description exceeds `--tool-description-max-chars` (default 500 characters) |
| `MCP020` | `medium`/`high` | Total estimated tool-schema tokens exceed `--max-tokens` (`high` if > 2x budget) — see [docs/BENCHMARK.md](docs/BENCHMARK.md) |
| `MCP021` | `low` | Single tool definition exceeds `--tool-max-tokens` |
| `MCP030` | `critical` | Server crashed, closed `stdout`, or timed out on malformed `tools/call` input (requires `--fuzz`) |
| `MCP031` | `medium` | Server returned internal error (`-32603`) or leaked a stack trace during fuzzing (requires `--fuzz`) |
| `MCP032` | `info` | Fuzzing skipped tools not marked `readOnlyHint=true` (or marked `destructiveHint=true`) |

### Fuzzing Probes (`--fuzz`)

By default `--fuzz` only invokes tools annotated with `annotations.readOnlyHint=true` (and skips `destructiveHint=true`). For each selected tool, it sends up to 3 read-only edge-case probes:
1. `empty-args`: `{}` (checks missing-required-argument handling)
2. `wrong-types`: mismatched JSON types per declared property (e.g. integer for `string`, object for `number`)
3. `path-traversal`: `"../../etc/passwd\x00"` for declared `string` properties

## Configuration File (`.mcpcheck.json`)

If `.mcpcheck.json` exists in the current directory (or you pass `--config path/to/file.json`), `mcp-check` loads project defaults automatically. Explicit CLI flags always override config values (`CLI flags > .mcpcheck.json > defaults`).

```json
{
  "max_tokens": 4000,
  "tool_max_tokens": 800,
  "tool_description_max_chars": 500,
  "fail_on": "high",
  "ignore_rules": ["MCP012"],
  "format": "text",
  "lang": "en",
  "fuzz": false
}
```

## GitHub Actions

```yaml
- name: Check MCP server
  uses: ivaldesb/mcp-check@v0.6.2
  with:
    cmd: "node dist/index.js"
    fuzz: "true"
    format: sarif
    output-file: mcp-check.sarif

- name: Upload SARIF
  if: always()
  uses: github/codeql-action/upload-sarif@v3
  with:
    sarif_file: mcp-check.sarif
```

### Python (FastMCP / `uv`)

```yaml
- uses: astral-sh/setup-uv@v5
- run: uv sync --frozen
- name: Check FastMCP server
  uses: ivaldesb/mcp-check@v0.6.2
  with:
    cmd: "uv run python server.py"
    format: junit
    output-file: mcp-check.xml
```

### TypeScript (MCP SDK)

```yaml
- uses: actions/setup-node@v4
  with:
    node-version: "22"
- run: npm ci && npm run build
- name: Check TypeScript MCP server
  uses: ivaldesb/mcp-check@v0.6.2
  with:
    cmd: "node dist/index.js"
    format: junit
    output-file: mcp-check.xml
```

## Accessibility

- **Screen-reader friendly:** All findings include explicit severity words (`[CRITICAL]`, `[HIGH]`, `[MEDIUM]`, `[LOW]`, `[INFO]`) and never rely on color or emojis alone.
- **No ANSI escape codes:** Output is always plain text, compatible with `NO_COLOR` and `--no-color`, CI logs, and piped tools.
- **Low-noise mode:** Use `--quiet` (`-q`) to show only findings and the final `PASS`/`FAIL` result.
- **Deterministic output:** Property schema findings are sorted alphabetically for reproducible diffs and CI logs.
- **Bilingual CLI & docs:** Switch text report output with `--lang en` / `--lang es` (or `MCP_CHECK_LANG=es`).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## Contributors

Thanks to everyone who has helped improve `mcp-check` — see the full [contributors list](https://github.com/ivaldesb/mcp-check/graphs/contributors):

- [@Eljees](https://github.com/Eljees) — `action.yml` YAML fix ([#7](https://github.com/ivaldesb/mcp-check/pull/7))
- [@Phoenix0531-sudo](https://github.com/Phoenix0531-sudo) — JUnit XML output (`--format junit`) & Windows test report ([#6](https://github.com/ivaldesb/mcp-check/pull/6))
- [@Fr0styBox](https://github.com/Fr0styBox) — `MCP018` tool description length rule & `--tool-description-max-chars` ([#5](https://github.com/ivaldesb/mcp-check/pull/5))

## License

MIT License — see [LICENSE](LICENSE).
