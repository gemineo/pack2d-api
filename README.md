# pack2d-api

A thin HTTP service that wraps the [pack2d](https://github.com/gemineo/pack2d) library. Exposes compress/encode, decode, barcode generation, and payload inspection over a JSON REST API.

```
POST /api/v1/encode   → compress + base45-encode a payload
POST /api/v1/decode   → reverse the above
POST /api/v1/barcode  → encode and generate a QR/DataMatrix image
POST /api/v1/inspect  → parse header metadata without full decode
GET  /healthz         → liveness probe
GET  /readyz          → readiness probe
GET  /docs            → Swagger UI
GET  /docs/openapi.yaml
```

All business logic (compression, serialization, barcode rendering) is delegated to the pack2d library. This service adds HTTP routing, authentication, configuration, and structured logging only.

---

## Quick start

### Docker

```bash
docker compose up
curl -s http://localhost:8080/healthz
```

### Binary

```bash
make build
PACK2D_AUTH_ENABLED=false ./bin/pack2d-api
```

---

## API

All `/api/v1/*` endpoints require an `X-API-Key` header (unless auth is disabled).

### Encode

```bash
curl -s -X POST http://localhost:8080/api/v1/encode \
  -H "X-API-Key: secret" \
  -H "Content-Type: application/json" \
  -d '{"data":"{\"patient\":\"John\"}","input_type":"json","compression":"zstd"}'
```

```json
{
  "encoded": "U20/ J799...",
  "stats": {
    "input_bytes": 18,
    "compressed_bytes": 22,
    "encoded_bytes": 31,
    "compression_ratio": 1.72
  }
}
```

**Request fields:**

| Field | Type | Default | Description |
|---|---|---|---|
| `data` | string | required | Payload to encode |
| `input_type` | string | `raw` | `raw`, `json`, `xml`, `cbor` |
| `compression` | string | config default (`zlib`) | `zlib`, `zstd`, `brotli` |
| `compression_level` | int | algorithm default | zlib: 0–9; zstd: 1–4; brotli: 0–11 |
| `encoding` | string | `utf-8` | Source charset (IANA name) |
| `dictionary_id` | uint16 | — | ID of a pre-trained zstd dictionary |

### Decode

```bash
curl -s -X POST http://localhost:8080/api/v1/decode \
  -H "X-API-Key: secret" \
  -H "Content-Type: application/json" \
  -d '{"encoded":"U20/ J799..."}'
```

```json
{
  "data": "{\"patient\":\"John\"}",
  "stats": { "input_bytes": 31, "compressed_bytes": 22, "encoded_bytes": 31, "compression_ratio": 1.72 }
}
```

If the decoded bytes are not valid UTF-8, the response uses `data_base64` (base64-encoded) and `"encoding":"base64"` instead of `data`.

### Barcode

```bash
curl -s -X POST http://localhost:8080/api/v1/barcode \
  -H "X-API-Key: secret" \
  -H "Content-Type: application/json" \
  -d '{"data":"hello","barcode_type":"qrcode","image_format":"png","size":256}' \
  -o barcode.png
```

Returns binary image bytes with `Content-Type: image/png` or `image/svg+xml`.

**Additional request fields:**

| Field | Type | Default | Description |
|---|---|---|---|
| `barcode_type` | string | config default (`qrcode`) | `qrcode`, `datamatrix` |
| `image_format` | string | config default (`png`) | `png`, `svg` |
| `size` | int | `256` | Image dimension in pixels (max: `barcode.max_size`) |
| `error_correction` | string | `M` | QR only: `L`, `M`, `Q`, `H` |
| `quiet_zone` | int | `4` | Quiet zone width in modules |

### Inspect

```bash
curl -s -X POST http://localhost:8080/api/v1/inspect \
  -H "X-API-Key: secret" \
  -H "Content-Type: application/json" \
  -d '{"encoded":"U20/ J799..."}'
```

```json
{
  "compression": "zstd",
  "serialization": "json",
  "has_dictionary": false,
  "version": 1,
  "compatible_barcodes": ["qrcode", "datamatrix"]
}
```

---

## Configuration

Configuration is resolved in three layers (last wins):

1. Hardcoded defaults
2. YAML file at path set by `PACK2D_CONFIG` env var
3. Environment variables with prefix `PACK2D_`

### YAML example

```yaml
server:
  host: 0.0.0.0
  port: 8080
  read_timeout: 10s
  write_timeout: 30s
  max_body_size: 1048576   # bytes

auth:
  enabled: true
  mode: apikey
  api_keys:
    - secret1
    - secret2

compression:
  default: zlib

dictionary:
  path: /data/dictionaries   # leave empty for in-memory store

barcode:
  default_type: qrcode
  default_format: png
  max_size: 2048

logging:
  level: info    # debug, info, warn, error
  format: json   # json or text
```

### Environment variables

| Variable | Example | Description |
|---|---|---|
| `PACK2D_CONFIG` | `/etc/pack2d/config.yaml` | Path to YAML config file |
| `PACK2D_SERVER_PORT` | `9090` | HTTP listen port |
| `PACK2D_SERVER_HOST` | `127.0.0.1` | HTTP listen address |
| `PACK2D_AUTH_ENABLED` | `false` | Disable API key authentication |
| `PACK2D_COMPRESSION_DEFAULT` | `zstd` | Default compression algorithm |
| `PACK2D_LOGGING_LEVEL` | `debug` | Log level |
| `PACK2D_LOGGING_FORMAT` | `text` | Log format (`json` or `text`) |
| `PACK2D_DICTIONARY_PATH` | `/data/dicts` | Dictionary store directory |

API keys can only be set via YAML — not via environment variables.

---

## Dictionary-assisted compression

For repetitive domain-specific payloads (FHIR, EDI, etc.), a pre-trained zstd dictionary can significantly reduce encoded size. Train dictionaries using the `pack2d` CLI:

```bash
pack2d dict train --name fhir-patient --samples ./samples/ --output /data/dictionaries/
```

Then mount `/data/dictionaries` into the container and set `PACK2D_DICTIONARY_PATH=/data/dictionaries`. Reference dictionaries by ID in encode requests via `dictionary_id`.

---

## Development

```bash
task build        # compile to bin/pack2d-api
task test         # go test -race -count=1 ./...
task coverage     # test with HTML coverage report
task lint         # golangci-lint run ./...
task tidy         # go mod tidy
task clean        # remove bin/ and coverage files
task ci           # fmt:check + vet + test + lint (full CI pipeline)
```

### Run locally without auth

```bash
task build
PACK2D_AUTH_ENABLED=false ./bin/pack2d-api
```

### Docker

```bash
task docker:build   # build image
task docker:up      # start via docker compose
task docker:down    # stop
```

---

## Error responses

All errors follow a consistent JSON shape:

```json
{
  "error": {
    "code": "DECODE_FAILED",
    "message": "pack2d: invalid header byte"
  }
}
```

| HTTP status | Code | Cause |
|---|---|---|
| 400 | `INVALID_INPUT` | Missing or malformed request fields |
| 400 | `DECODE_FAILED` | Invalid header or corrupted encoded data |
| 401 | `UNAUTHORIZED` | Missing or invalid `X-API-Key` |
| 404 | `DICTIONARY_NOT_FOUND` | Requested dictionary ID does not exist |
| 413 | `PAYLOAD_TOO_LARGE` | Payload exceeds barcode capacity or `max_body_size` |
| 422 | `UNSUPPORTED_ALGORITHM` | Unknown compression or serialization type |
| 500 | `INTERNAL_ERROR` | Unexpected server error |

Every response includes an `X-Request-ID` header for tracing.

---

## Companion project

- **pack2d** (`github.com/gemineo/pack2d`) — core library; no HTTP dependency
- **pack2d-api** (this repo) — HTTP service wrapping the library
