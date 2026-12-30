# Benchmark & Token Estimation Methodology

This document records the exact servers, versions, commands, and empirical BPE calibration used to validate `mcp-check`.

## Audit Scope & Environment

- **Date:** 2026-12-30
- **Mode:** Read-only (`initialize` → `notifications/initialized` → `tools/list`, **no `--fuzz`**, no credentials)
- **What `mcp-check` measures:** Compact JSON size of each tool definition (`name`, `description`, `inputSchema`, `annotations`) using a zero-dependency offline heuristic (`ceil(len(jsonBytes) / 4.0)`). It intentionally excludes client-specific system prompts and proprietary tool-wrapping tokens, which vary by LLM client.

## 10 Public MCP Servers Audited

| # | Alias | Package | Runtime | Version | Upstream Repository | Reproducible Command |
| :-: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `filesystem` | `@modelcontextprotocol/server-filesystem` | `npx` | `2.6.0` | https://github.com/modelcontextprotocol/servers | `npx -y @modelcontextprotocol/server-filesystem /tmp/sandbox` |
| 2 | `memory` | `@modelcontextprotocol/server-memory` | `npx` | `2.2.4` | https://github.com/modelcontextprotocol/servers | `npx -y @modelcontextprotocol/server-memory` |
| 3 | `sequential-thinking` | `@modelcontextprotocol/server-sequential-thinking` | `npx` | `2.2.2` | https://github.com/modelcontextprotocol/servers | `npx -y @modelcontextprotocol/server-sequential-thinking` |
| 4 | `everything` | `@modelcontextprotocol/server-everything` | `npx` | `2.5.1` | https://github.com/modelcontextprotocol/servers | `npx -y @modelcontextprotocol/server-everything` |
| 5 | `fetch` | `mcp-server-fetch` | `uvx` | `2026.12.25` | https://github.com/modelcontextprotocol/servers | `uvx mcp-server-fetch` |
| 6 | `time` | `mcp-server-time` | `uvx` | `2026.12.25` | https://github.com/modelcontextprotocol/servers | `uvx mcp-server-time` |
| 7 | `git` | `mcp-server-git` | `uvx` | `2026.12.25` | https://github.com/modelcontextprotocol/servers | `uvx mcp-server-git --repository /tmp/sandbox` |
| 8 | `sqlite` | `mcp-server-sqlite` | `uvx` | *(crash on startup)* | https://github.com/modelcontextprotocol/servers-archived | `uvx mcp-server-sqlite --db-path /tmp/sandbox/test.db` |
| 9 | `playwright` | `@playwright/mcp` | `npx` | `1.67.0-alpha-2026-12-17` | https://github.com/microsoft/playwright-mcp | `npx -y @playwright/mcp` |
| 10 | `context7` | `@upstash/context7-mcp` | `npx` | `4.9.21` | https://github.com/upstash/context7 | `npx -y @upstash/context7-mcp` |

### Note on `mcp-server-sqlite`

The reference `mcp-server-sqlite` server was moved to [`modelcontextprotocol/servers-archived`](https://github.com/modelcontextprotocol/servers-archived). As of 2026-12-29, installing it via `uvx mcp-server-sqlite` fails immediately during startup against the current Python `mcp` SDK:

```text
[CRITICAL] MCP001: initialize request failed: stdio client closed (stderr: AttributeError: 'Server' object has no attribute 'list_resources')
```

## Empirical Token Calibration (`mcp-check` vs. Raw `bytes/4` vs. `tiktoken` BPE)

To verify how closely the zero-dependency `ceil(bytes / 4.0)` heuristic tracks real BPE tokenizers without adding third-party Go dependencies, we ran both `mcp-check` (which measures standard tool-calling fields: `name`, `description`, `inputSchema`, `annotations`) and [`scripts/calibrate-tokens.py`](../scripts/calibrate-tokens.py) (which measures the **full raw `tools/list` JSON**, including optional metadata like `outputSchema` and `title`):

```bash
uvx --with tiktoken python3 scripts/calibrate-tokens.py
```

| Server | Version | Tools | `mcp-check` (`protocol.Tool`) | Raw Bytes | Raw `bytes/4` | `o200k_base` | Err vs `o200k` | `cl100k_base` | Err vs `cl100k` | B/tok (`o200k`) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `filesystem` | `2.6.0` | 18 | **4,610** | 22,739 | 5,691 | 5,028 | +13.2% | 4,976 | +14.4% | 4.52 |
| `memory` | `2.2.4` | 9 | **2,350** | 15,720 | 3,933 | 3,458 | +13.7% | 3,357 | +17.2% | 4.55 |
| `sequential-thinking` | `2.2.2` | 1 | **584** | 2,799 | 700 | 620 | +12.9% | 610 | +14.8% | 4.51 |
| `everything` | `2.5.1` | 16 | **2,287** | 25,694 | 6,430 | 11,160 | -42.4% | 11,925 | -46.1% | 2.30 |
| `fetch` | `2026.12.25` | 1 | **356** | 1,422 | 356 | 317 | +12.3% | 309 | +15.2% | 4.49 |
| `time` | `2026.12.25` | 3 | **634** | 4,161 | 1,041 | 1,005 | +3.6% | 971 | +7.2% | 4.14 |
| `git` | `2026.12.25` | 15 | **2,421** | 10,587 | 2,651 | 2,500 | +6.0% | 2,415 | +9.8% | 4.23 |
| `playwright` | `1.67.0-alpha-2026-12-17` | 25 | **5,303** | 21,831 | 5,469 | 4,720 | +15.9% | 4,613 | +18.6% | 4.63 |
| `context7` | `4.9.21` | 2 | **1,438** | 5,892 | 1,474 | 1,298 | +13.6% | 1,304 | +13.0% | 4.54 |
| **Totals** | — | **90** | **19,983** | **110,845** | **27,745** | **30,106** | *MAPE 14.8%* | **30,480** | *MAPE 17.3%* | **3.68** |

### Key Takeaways & Limitations

1. **Consistent on typical JSON schemas:** Across the 8 standard MCP servers (excluding `everything`), real BPE density ranges from **4.14 to 4.63 bytes/token** (`o200k_base`) and **4.29 to 4.73 bytes/token** (`cl100k_base`). `bytes / 4.0` is slightly conservative (overestimates by ~3.6%–15.9% on `o200k_base`), which is desirable for CI budget checks.
2. **Outlier warning (`everything`):** Servers with heavy numeric/symbol enums or dense non-prose payloads (`everything`: `2.30` B/tok on `o200k_base`) can cause `bytes / 4.0` to underestimate actual BPE token count.
3. **Raw payload vs. `protocol.Tool`:** `mcp-check` unmarshals only standard tool-calling fields (`name`, `description`, `inputSchema`, `annotations`), so its reported byte count omits optional server metadata such as `outputSchema` or `title` that appear in raw `tools/list` responses.
4. **Client framing excluded:** Real API billing/context usage also includes each client's system prompt and tool-use formatting wrapper. For exact billing numbers, use your provider's token-counting API.

## v0.6.2 Rule Signal & JUnit XML Verification

Re-running `mcp-check` against the 9 active public servers above (read-only, `--timeout 25s`, 14s total):

- **Blocking false positives (`critical`/`high`):** `0` across all 9 servers (90 tools total).
- **`MCP018` (`--tool-description-max-chars 500`, `low`):** Flagged **5 of 90 tools** — `filesystem` (2), `sequential-thinking` (1), and `context7` (2) — with 0 findings on `memory`, `everything`, `fetch`, `time`, `git`, and `playwright`.
- **`MCP020` (`--max-tokens 4000`, `medium`):** Flagged `filesystem` (4,610 est. tokens) and `playwright` (5,303 est. tokens).
- **`--format junit`:** Verified well-formed XML with trailing LF via Python `xml.etree.ElementTree.fromstring` on both `time` (`0` tests, `0` failures at `high` and `low`) and `filesystem` (`3` tests, `0` failures / exit `0` at `--fail-on high`; `3` tests, `3` failures / exit `1` at `--fail-on low`).
