# bing-cli

CLI wrapper around Bing Search backed by the [kimi-webbridge](https://www.kimi.com/features/webbridge) browser daemon. Runs inside your real Chrome session — no API key needed — and emits JSON on stdout.

## Commands

| Command | Usage | Returns |
|---|---|---|
| `search` | `bing-cli search <query> [--limit 10]` | `{query, count, results: [{title, url, snippet, source}]}` |

All output:

```json
{"ok": true, "data": ...}
```
or on failure (non-zero exit):

```json
{"ok": false, "error": {"code": "...", "message": "..."}}
```

## Prerequisites

**kimi-webbridge daemon** running on `127.0.0.1:10086` — install from https://www.kimi.com/features/webbridge.

## Install

**Build from source** (requires Go 1.25+):

```bash
go build -o bing-cli .
./bing-cli search "claude code"
```

## Quick test

```bash
./bing-cli search "claude code" --limit 3
./bing-cli search "英格兰 阿根廷 世界杯" --limit 5
```

## Layout

```
bing-cli/
├── main.go                # entrypoint
├── browser/client.go      # kimi-webbridge HTTP client
├── output/output.go       # JSON contract: {ok, data} / {ok, error}
├── bing/
│   └── search.go          # search command backend (DOM extractor)
└── cmd/
    └── root.go            # Cobra CLI definition
```

## Notes

- Bing encrypts the real link target in the `href` of each result's `<h2 a>` (a proprietary redirect through `/ck/a`). The CLI automatically follows each redirect (HTTP GET) and extracts the real URL from the response HTML, so `url` is always the complete, usable destination.
- Selectors pinned to `li.b_algo` + `h2 a` + `cite` + `p`. If Bing reflows, re-run the archaeology protocol and update `bing/search.go`.
