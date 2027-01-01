# Beanie MCP Server

[![CI](https://github.com/pixelotes/beanie/actions/workflows/ci.yml/badge.svg)](https://github.com/pixelotes/beanie/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A minimal [Model Context Protocol](https://modelcontextprotocol.io) server for local models: **a single Go binary with no dependencies** (standard library only), ~7 MB on disk and ~15 MB of RAM.

Tool descriptions and output are in Spanish, since they are aimed at Spanish-speaking chats.

## Tools

| Tool | What it does | Backend |
|---|---|---|
| `web_fetch` | Downloads a page and returns its main text as Markdown; front pages and lists keep their links. Wikipedia articles are read through its API | direct |
| `web_search` | Web search that returns page content, not just links | A chain you choose: Exa, Tavily, Jina, DuckDuckGo Lite (default) |
| `news` | Current headlines or news on a topic, each with source, time, link and summary | Google News RSS (no API key) |
| `search_wikipedia` | Searches for articles | Wikipedia API |
| `fetch_wikipedia` | Reads an article's intro, one section or the whole text | Wikipedia API |
| `get_weather` | Current weather and a 1–7 day forecast | Open-Meteo (no API key) |
| `get_datetime` | Current date, time and weekday | local |
| `calculate` | Expressions and one-unknown equations | local |

`calculate` accepts loose syntax: `2+2`, `2 + 2`, `2×3`, `2x3`, `2**10`, `2,5 * 2` (decimal comma), `2(3+1)`, `√16`, `3²`, `sin(30°)`, `20% de 150`, `150 + 10%`, `5!`, `log(8, 2)`, `mcd(12, 18)`. Linear and quadratic equations are solved exactly (`x^2 - 5x + 6 = 0`); anything else numerically (`2^x = 1024`, `sin(x) = 0.5`).

Long responses are cut (12,000 characters by default) and tell the model which `start_index` to use to keep reading.

## Usage

Prebuilt binaries for Linux, macOS and Windows, with `SHA256SUMS`, are on the [releases page](https://github.com/pixelotes/beanie/releases). Or build it:

```bash
make build                               # or: go build -trimpath -ldflags="-s -w" -o beanie .
./beanie                                 # stdio (Claude Desktop, etc.)
./beanie -transport http                # HTTP at http://127.0.0.1:8090/mcp
```

With Docker (`scratch` image, ~8 MB; the port is published on 127.0.0.1 only):

```bash
docker compose up -d --build
```

Cross-compiling, e.g. for a Raspberry Pi:

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o beanie .
```

### Claude Desktop

```json
{ "mcpServers": { "beanie": { "command": "/path/to/beanie" } } }
```

### Browser clients (llampart, llama.cpp web UI…)

Run in HTTP mode and allow the UI's origin (requests from any other browser origin get 403):

```bash
BEANIE_CORS_ORIGINS=https://chat.example.com ./beanie -transport http
```

## Configuration

| Variable | Default | |
|---|---|---|
| `MCP_TRANSPORT` | `stdio` | `stdio` or `http` |
| `MCP_ADDR` | `127.0.0.1:8090` | listen address in HTTP mode |
| `BEANIE_TIMEZONE` | `Europe/Madrid` | default zone for `get_datetime` |
| `BEANIE_MAX_CHARS` | `12000` | character cap per response |
| `BEANIE_CORS_ORIGINS` | empty | comma-separated browser origins allowed to call it (`*` for any); others get 403 |
| `BEANIE_TOKEN` | empty | require `Authorization: Bearer <token>` in HTTP mode |
| `BEANIE_INSECURE_NO_TOKEN` | empty | `1` allows listening on a non-loopback address without a token |
| `BEANIE_ALLOW_PRIVATE` | empty | `1` lets `web_fetch` reach local/private IPs |
| `BEANIE_SEARCH` | `duckduckgo` | `web_search` backends in order, comma-separated: `exa`, `tavily`, `jina`, `duckduckgo` (or `ddg`) |
| `EXA_API_KEY` | empty | Exa API key; without it Exa's keyless free tier is used |
| `TAVILY_API_KEY` | empty | Tavily API key (required to use `tavily`) |
| `JINA_API_KEY` | empty | Jina API key (required to use `jina`) |

## Web search

`web_search` tries the backends listed in `BEANIE_SEARCH`, in order, and returns the first answer. When one fails, is rate-limited or finds nothing, the next is tried and the model is told which ones failed. A backend that needs a key and has none is skipped (and logged at start-up); unknown names are ignored with a warning. Without `BEANIE_SEARCH`, only DuckDuckGo is used.

| Backend | Key | What it returns |
|---|---|---|
| `exa` | optional (`EXA_API_KEY`) | Highlights from each page, through [Exa](https://exa.ai)'s hosted MCP endpoint (keyless free tier is rate-limited) |
| `tavily` | `TAVILY_API_KEY` | Titles, URLs and a relevant extract of each page, from [Tavily](https://tavily.com)'s search API |
| `jina` | `JINA_API_KEY` | Titles, URLs and descriptions from [Jina](https://jina.ai)'s `s.jina.ai`; Beanie reads the top 3 pages itself |
| `duckduckgo` | none | DuckDuckGo Lite results, scraped; Beanie reads the top 3 pages itself. Datacenter IPs may get its anti-bot page |

For example, `BEANIE_SEARCH=exa,tavily,duckduckgo` uses Exa, then Tavily, then DuckDuckGo. With Jina and DuckDuckGo, `include_content: false` skips reading pages for a faster, links-only answer.

In HTTP mode a client can also send its own Exa key with the `X-Exa-Api-Key` header, which wins over `EXA_API_KEY`.

## News

Google News only gives headlines, and its links do not point to the medium. `news` follows each one to the real address and adds the description the page gives of itself, five at a time and within 7 seconds. Google does not document how to follow those links, so this can stop working: a news item that cannot be followed keeps its headline and Google's link. This also happens where Google asks for cookie consent first.

`details: false` returns only the headlines, without those requests. With a topic, `days` limits the age (7 by default); if there is nothing that recent, older news are returned and the answer says so.

## Routing without a model (Talos)

Each tool carries `_meta.talos` in `tools/list`: a category and example phrases in Spanish and English, from which [Talos](https://github.com/pixelotes/talos) routes a message to the tool without a language model. MCP keeps `_meta` for data that clients do not show a model, so it costs no tokens in chat clients.

```json
"_meta": {"talos": {"category": "news",
                    "examples": {"es": ["qué noticias hay hoy", "…"], "en": ["latest news", "…"]}}}
```

Categories: `search`, `news`, `encyclopedia`, `web`, `weather`, `time`, `calc`. Talos fills only `query`, `lang`, `text` and `place`, so `web_fetch`, `fetch_wikipedia` and `calculate` (which need `url`, `title` or `expression`) carry a category and no examples. For Talos, `web_search` and `search_wikipedia` fall back to `text` when there is no `query`, and `get_weather` to the place named in `text` (`…en Bilbao`) and then to `place`. With neither, `get_weather` asks for the city instead of failing: Talos shows the text as it comes. The routes live in `talos.go`.

## Security

- No shell commands or code execution: model input never reaches an external process.
- Without `BEANIE_TOKEN`, HTTP mode refuses to listen on anything but loopback (unless `BEANIE_INSECURE_NO_TOKEN=1`). The token is compared in constant time.
- Browser requests whose `Origin` is not in `BEANIE_CORS_ORIGINS` are rejected (DNS rebinding protection, as the MCP spec requires). Clients that are not browsers send no `Origin`.
- Outgoing requests only reach public addresses by default (checked after DNS resolution and on every redirect): loopback, private, link-local (including cloud metadata), CGNAT, NAT64/6to4/Teredo and other special-purpose ranges are blocked, so a page cannot make the model probe your network.
- When DuckDuckGo answers with its anti-bot page, `web_search` reports it as an error instead of "no results". Datacenter IPs are more likely to get it.
- Downloads are capped at 2 MB and 15 s; each tool call times out after 30 s.

## Development

```bash
make test    # go test -race ./...
make lint    # golangci-lint run
make fmt     # gofmt -w .
```

To release, push a tag: `git tag v4.1.0 && git push origin v4.1.0`. The Release workflow tests, cross-compiles and publishes the binaries.

The HTTP transport is stateless Streamable HTTP: `POST /mcp` with a JSON-RPC message returns a JSON reply. There are no sessions and no server-initiated streams. `GET /healthz` returns `ok`.

## License

[MIT](LICENSE)
