# mcp-check

[![CI](https://github.com/ivaldesb/mcp-check/actions/workflows/ci.yml/badge.svg)](https://github.com/ivaldesb/mcp-check/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ivaldesb/mcp-check)](https://github.com/ivaldesb/mcp-check/releases/latest)
[![GitHub Marketplace](https://img.shields.io/badge/Marketplace-MCP%20Check%20CI-blue?logo=github)](https://github.com/marketplace/actions/mcp-check-ci)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**Idiomas:** [English](README.md) | Español

CLI en Go **sin dependencias externas** para **pruebas de contrato, validación de esquemas, detección de contaminación en `stdout`, auditoría de presupuesto de tokens y fuzzing seguro** de servidores MCP (Model Context Protocol) sobre `stdio` y Streamable HTTP.

## Instalación / Compilación

```bash
# Instalación rápida (Linux/macOS, sin requerir Go; verifica SHA256 en checksums.txt)
curl -fsSL https://raw.githubusercontent.com/ivaldesb/mcp-check/main/install.sh | sh

# O con Go
go install github.com/ivaldesb/mcp-check/cmd/mcp-check@latest

# O compilar desde el código fuente
go build -o bin/mcp-check ./cmd/mcp-check
```

## Ejemplo de salida

```text
Reporte mcp-check
  servidor:      my-mcp-server 1.0.0
  transporte:    stdio
  protocolo:     2024-11-05
  herramientas:  2 (~106 tokens estimados)
  recursos:      1
  duración:      1ms

Herramientas con mayor costo estimado de tokens:
  - get_weather                  ~54 tokens (214 bytes)
  - list_items                   ~52 tokens (207 bytes)

Hallazgos (1):
  [LOW     ] MCP012 [herramienta: get_weather]: property "city" is missing a description
             sugerencia: Describe each parameter to improve LLM tool-calling accuracy.

Resultado: APROBADO
```

## ¿Por qué `mcp-check` y no MCP Inspector?

- **MCP Inspector** (`@modelcontextprotocol/inspector`) es una UI interactiva en Node.js pensada para depuración manual.
- **`mcp-check`** es un binario Go *headless* sin dependencias pensado como **gate determinista en CI**: códigos de salida (`0`/`1`/`2`), salida `SARIF`/`JSON`/`JUnit XML`, detección de `stdout` contaminado / procesos colgados y fuzzing seguro por `readOnlyHint`.
- En `initialize`, `mcp-check` usa por defecto `protocolVersion: 2024-11-05` para `stdio` y `2025-03-26` para Streamable HTTP (configurable con `--protocol-version`).

## Cómo funciona

`mcp-check` ejecuta un pipeline de 3 etapas y se integra con cualquier CI mediante códigos de salida estándar (`0`/`1`/`2`), `--format json`, `--format sarif` y `--format junit`:

1. **Transporte y handshake (`MCP001`–`MCP006`):** Inicia el servidor (`stdio` o Streamable HTTP), valida `initialize`, `tools/list`, `resources/list` y `prompts/list`, y atrapa fallos de arranque/SDK (mostrando la última línea de `stderr`), contaminación de `stdout` y procesos colgados al cerrar `stdin`.
2. **Esquemas, seguridad y tokens (`MCP010`–`MCP021`):** Valida compatibilidad JSON Schema (claves `required`, `array.items`, combinadores raíz), busca Unicode invisible y patrones de *tool poisoning*, y estima el costo de tokens de las definiciones de herramientas.
3. **Fuzzing seguro opcional (`MCP030`–`MCP032`):** Con `--fuzz`, prueba únicamente herramientas marcadas con `annotations.readOnlyHint=true` para detectar caídas o *stack traces* expuestos.

## Uso

Pasa el comando del servidor después de `--`, mediante `--cmd`, o usa `--url` para Streamable HTTP:

```bash
# Argumentos posicionales después de --
mcp-check -- node dist/index.js

# Comando como cadena
mcp-check --cmd "python3 server.py"

# Servidor Streamable HTTP con header personalizado
mcp-check --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"

# Reporte en español en modo compacto
mcp-check --lang es --quiet -- node dist/index.js

# Con fuzzing seguro (solo readOnlyHint=true por defecto) y salida SARIF
mcp-check --fuzz --format sarif --output mcp-check.sarif -- node dist/index.js

# XML de JUnit para reportes de pruebas en CI
mcp-check --format junit --fail-on medium --output mcp-check.xml -- node dist/index.js
```

## Flags

| Flag | Default | Descripción |
| :--- | :--- | :--- |
| `--cmd` | `""` | Comando para iniciar el servidor MCP `stdio` (alternativa a `-- <args...>`) |
| `--config` | `""` | Ruta al archivo `.mcpcheck.json` (se carga automáticamente si existe) |
| `--output`, `-o` | `""` | Escribe el reporte en un archivo en lugar de `stdout` |
| `--url` | `""` | URL del endpoint Streamable HTTP de MCP (alternativa al comando `stdio`) |
| `--header` | `[]` | Header HTTP repetible en formato `"Key: Value"` (se usa con `--url`) |
| `--protocol-version` | auto | `protocolVersion` MCP en `initialize` (`2024-11-05` stdio, `2025-03-26` HTTP) |
| `--ignore` | `""` | Lista separada por comas de reglas a ignorar (ej. `MCP012,MCP020`) |
| `--fail-on` | `high` | Severidad mínima que devuelve código `1` (`critical`, `high`, `medium`, `low`) |
| `--timeout` | `10s` | Timeout por solicitud JSON-RPC |
| `--max-tokens` | `4000` | Presupuesto total estimado de tokens para esquemas de tools |
| `--tool-max-tokens` | `800` | Umbral de advertencia por herramienta |
| `--tool-description-max-chars` | `500` | Umbral de advertencia por longitud de la descripción de una herramienta (`MCP018`) |
| `--format` | `text` | Formato de salida: `text`, `json`, `sarif` o `junit` |
| `--lang` | `en` | Idioma del reporte en texto: `en` o `es` (variable: `MCP_CHECK_LANG`) |
| `--quiet`, `-q` | `false` | Muestra solo hallazgos y el resultado final |
| `--no-color` | `true` | Compatibilidad CLI (la salida siempre es texto plano sin ANSI; respeta `NO_COLOR`) |
| `--fuzz` | `false` | Habilita pruebas seguras de `tools/call` (solo `readOnlyHint=true` por defecto) |
| `--fuzz-tools` | `""` | Lista separada por comas de herramientas a probar con fuzzing |
| `--fuzz-unsafe` | `false` | Permite fuzzing en herramientas sin `readOnlyHint=true` (incluye destructivas) |
| `--version` | `false` | Imprime la versión y sale |

## Códigos de salida

- `0` — Aprobado (sin hallazgos con severidad igual o superior a `--fail-on`)
- `1` — Fallido (uno o más hallazgos con severidad igual o superior a `--fail-on`)
- `2` — Error de uso del CLI, fallo al iniciar el servidor o fallo al escribir el informe

## Reglas

| Regla | Severidad | Descripción |
| :--- | :--- | :--- |
| `MCP001` | `critical` | `initialize` falló, expiró, devolvió error RPC u omitió campos requeridos |
| `MCP002` | `high` | Líneas no-JSON escritas en `stdout` (rompe JSON-RPC; usar `stderr`) |
| `MCP003` | `medium` | El servidor no cerró limpiamente en 2s tras cerrar `stdin` |
| `MCP004` | `critical` | `tools/list` falló o devolvió un payload inválido |
| `MCP005` | `high` | `resources/list` falló o devolvió un payload inválido (si anuncia la capacidad) |
| `MCP006` | `high` | `prompts/list` falló o devolvió un payload inválido (si anuncia la capacidad) |
| `MCP010` | `critical`/`high` | Nombre de tool duplicado, `inputSchema` faltante/no-objeto o `required` ausente en `properties` |
| `MCP011` | `medium` | `oneOf`/`anyOf`/`allOf`/`not` en nivel raíz, `$ref` sin resolver o propiedad sin tipo válido |
| `MCP012` | `low` | Descripción vacía/muy corta en tool, propiedad, recurso o prompt |
| `MCP013` | `high` | Nombre de tool fuera de `^[a-zA-Z0-9_-]{1,64}$` |
| `MCP014` | `high` | Recurso sin `uri`/`name` o con `uri` duplicada |
| `MCP015` | `high` | Prompt sin `name`, `name` duplicado o argumento sin `name` |
| `MCP016` | `high` | Propiedad de tipo `array` sin un esquema `items` válido |
| `MCP017` | `critical`/`high` | Higiene defensiva de metadatos (lint estático, no un firewall de *prompt injection*): Unicode invisible/bidi (`critical`) o patrón sospechoso de *tool poisoning* (`high`) |
| `MCP018` | `low` | La descripción de una herramienta supera `--tool-description-max-chars` (500 caracteres por defecto) |
| `MCP020` | `medium`/`high` | Total estimado de tokens supera `--max-tokens` (`high` si supera 2x) — ver [docs/BENCHMARK.md](docs/BENCHMARK.md) |
| `MCP021` | `low` | Una herramienta individual supera `--tool-max-tokens` |
| `MCP030` | `critical` | El servidor se cayó, cerró `stdout` o expiró en una prueba `--fuzz` |
| `MCP031` | `medium` | Error interno (`-32603`) o *stack trace* expuesto durante `--fuzz` |
| `MCP032` | `info` | Fuzzing omitió herramientas sin `readOnlyHint=true` (o marcadas `destructiveHint=true`) |

### Sondas del fuzzer (`--fuzz`)

Por defecto `--fuzz` solo invoca herramientas con `annotations.readOnlyHint=true` (y omite `destructiveHint=true`). Para cada herramienta seleccionada envía hasta 3 sondas de borde:
1. `empty-args`: `{}` (valida manejo de parámetros requeridos faltantes)
2. `wrong-types`: tipos JSON incorrectos por propiedad declarada (ej. entero para `string`, objeto para `number`)
3. `path-traversal`: `"../../etc/passwd\x00"` en propiedades de tipo `string`

## Archivo de configuración (`.mcpcheck.json`)

Si existe `.mcpcheck.json` en el directorio actual (o pasas `--config ruta/archivo.json`), `mcp-check` carga los valores por defecto del proyecto automáticamente. Los flags explícitos de CLI siempre tienen prioridad (`CLI flags > .mcpcheck.json > defaults`).

```json
{
  "max_tokens": 4000,
  "tool_max_tokens": 800,
  "tool_description_max_chars": 500,
  "fail_on": "high",
  "ignore_rules": ["MCP012"],
  "format": "text",
  "lang": "es",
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
    lang: "es"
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

## Accesibilidad

- **Compatible con lectores de pantalla:** Todos los hallazgos usan etiquetas explícitas de severidad (`[CRITICAL]`, `[HIGH]`, `[MEDIUM]`, `[LOW]`, `[INFO]`) y nunca dependen solo de color ni emojis.
- **Sin códigos de escape ANSI:** La salida siempre es texto plano, compatible con `NO_COLOR`, `--no-color`, logs de CI y tuberías.
- **Modo compacto:** Usa `--quiet` (`-q`) para ver únicamente los hallazgos y el resultado final.
- **Salida determinista:** Las validaciones de propiedades se ordenan alfabéticamente para logs reproducibles.
- **Bilingüe:** Cambia el idioma del reporte con `--lang en` o `--lang es` (o `MCP_CHECK_LANG=es`).

## Contribuir

Ver [CONTRIBUTING.es.md](CONTRIBUTING.es.md) (o [CONTRIBUTING.md](CONTRIBUTING.md) en inglés).

## Contribuidores

Gracias a quienes han ayudado a mejorar `mcp-check` — ver la [lista completa de contribuidores](https://github.com/ivaldesb/mcp-check/graphs/contributors):

- [@Eljees](https://github.com/Eljees) — corrección YAML en `action.yml` ([#7](https://github.com/ivaldesb/mcp-check/pull/7))
- [@Phoenix0531-sudo](https://github.com/Phoenix0531-sudo) — salida JUnit XML (`--format junit`) y reporte de tests en Windows ([#6](https://github.com/ivaldesb/mcp-check/pull/6))
- [@Fr0styBox](https://github.com/Fr0styBox) — regla `MCP018` de longitud de descripciones y `--tool-description-max-chars` ([#5](https://github.com/ivaldesb/mcp-check/pull/5))

## Licencia

Licencia MIT — ver [LICENSE](LICENSE).
