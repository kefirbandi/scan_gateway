# scan-gateway

Let a web page scan documents from a scanner attached to the user's computer.

> **AI-generated:** practically all of the code and documentation in this repository was written by AI ([Claude Code](https://claude.com/claude-code)), directed by the author. Review it before you rely on it.

## The problem

A web application running in a browser cannot drive a scanner. Without help, the user has to scan with a separate program, save the file, find it and upload it.

scan-gateway is a small program that runs on the user's computer and offers the scanner as a local HTTP API. The web page sends one request and gets the scanned document back as a PDF.

```
web page  --POST /scan-->  scan-gateway (127.0.0.1)  -->  NAPS2  -->  scanner
          <----- PDF ----
```

The scanning itself is done by [NAPS2](https://www.naps2.com/) through its command-line interface.

## Requirements

- [NAPS2](https://www.naps2.com/) installed on the computer with the scanner.
- A scanning profile created in NAPS2. The gateway selects it by name.
- [Go](https://go.dev/) 1.22 or newer, to build.

NAPS2 and a scanner are not needed for the `dummy` and `file` backends.

## Build

```sh
make all              # Linux and Windows (amd64), into dist/
make build-linux      # dist/scan-gateway-linux-amd64
make build-windows    # dist/scan-gateway-windows-amd64.exe
```

Without `make`, run `go build`.

## Quick start

Start the gateway with the dummy backend, which needs no scanner:

```sh
./dist/scan-gateway-linux-amd64 config_examples/config.dummy.json
```

In another terminal:

```sh
curl -X POST http://127.0.0.1:8765/scan -o out.pdf
```

## Configuration

The only argument is the path to a JSON config file:

```json
{
  "port": 8765,
  "backend": "naps2_profile",
  "backend_options": { "executable": "naps2.console", "profile": "MyProfile" },
  "cors_origins": ["https://app.example.com"]
}
```

| Key | Meaning |
|-----|---------|
| `port` | Port to listen on, on `127.0.0.1` only. Default: 8765. |
| `backend` | `naps2_profile`, `dummy` or `file`. |
| `backend_options` | Settings for the chosen backend, see below. |
| `cors_origins` | Web origins (scheme, host and port) allowed to use the gateway. |

| Backend | Options | Result |
|---------|---------|--------|
| `naps2_profile` | `executable`: NAPS2 console command or full path. `profile`: NAPS2 profile name. Both required. | Scans with NAPS2. |
| `dummy` | `text` (optional) | A generated one-page PDF. |
| `file` | `path` (required) | The PDF at that path. |

On Windows the executable is `NAPS2.Console.exe`; in JSON, write backslashes in its path twice (`\\`). See [config_examples/](config_examples/) for complete files.

## API

| Request | Response |
|---------|----------|
| `POST /scan` | `200` with `application/pdf`; `500` with a text message if scanning fails. |
| `GET /healthz` | `{"status":"ok","backend":"..."}` |

A request from an origin that is not allowed gets `403`.

### Example page

[examples/index.html](examples/index.html) checks that the gateway is running, offers a Scan button, and shows the result with a download link. Put your own processing in its `handleScan(pdf)` function.

The page must be served from an origin listed in `cors_origins`; opening it as a file does not work. With the gateway running on `config_examples/config.dummy.json`, start any static web server on port 8000, for example:

```sh
python3 -m http.server 8000 --bind 127.0.0.1 --directory examples
```

Then open <http://localhost:8000>.

The essential request:

```js
const res = await fetch("http://127.0.0.1:8765/scan", { method: "POST" });
if (!res.ok) throw new Error(await res.text());
const pdf = await res.blob();
```

Some browsers ask the user for permission, or block the request, when a website contacts an address on the local computer.

## Security

- The gateway listens on `127.0.0.1` only.
- Browser requests are accepted only from origins listed in `cors_origins`. If the list is empty or missing, no website can use the gateway. `"*"` allows **every** website to scan and read the result; do not use it.
- There is no authentication. Requests without an `Origin` header, such as from `curl` or any other local program, are always accepted, including those of other users on the same computer.

## Limitations

- Simultaneous scan requests are not queued.
- There is no scan timeout.
- The service does not install itself or start automatically.

## Development

```sh
go test ./...
```

To add a backend:

1. Create `backend_<name>.go` with a `new<Name>` factory of signature `func(options map[string]any) (Backend, error)`.
2. Register it in the `registry` map in `backend.go`.
3. Rebuild.

## License

[MIT](LICENSE)
