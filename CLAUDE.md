# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Purpose

A small Go HTTP gateway that exposes a scanner (or scanner-like backend) over a local REST API, intended to be called from a browser frontend. The single useful endpoint is `POST /scan`, which returns an `application/pdf` body.

## Building & Running

```sh
make all    # dist/scan-gateway-linux-amd64, dist/scan-gateway-windows-amd64.exe
./dist/scan-gateway-linux-amd64 config_examples/config.dummy.json
```

The app loads the config file specified in the first, mandatory argument.
Run the tests with `go test ./...`. There is no linter config.

## Architecture

The gateway is intentionally thin: `main.go` is the only entry point, and all device-specific logic lives behind a backend interface.

- `main.go` reads the config, looks up `config["backend"]` in the registry and calls its factory with `config["backend_options"]`.
- `backend.go` defines the contract: `Scan() ([]byte, error)`, where the bytes are a PDF streamed directly to the HTTP response. Adding a new scanner means a new `backend_<name>.go` with a factory, registered in `backend.go`'s `registry` map.
- `backend_dummy.go` hand-assembles a minimal valid PDF (no PDF library dependency) — useful for frontend development without a physical scanner.
- `backend_naps2_profile.go` shells out to the NAPS2 CLI (`executable` option), requiring a named `profile` in `backend_options`.
- `backend_file.go` reads a PDF from the `path` option.

CORS origins are configured per-deployment via `cors_origins` in the config file, since the browser frontend lives on a separate origin. Requests with an unlisted `Origin` header get 403; an empty list allows no browser origins.

## Workflow Preferences

- When creating new files, always `git add` them (but do not commit automatically).
- In planning mode: Be creative! Be interactive! Ask questions! Let's work together!
- When go code changes -> compile go

## Test functionality

 curl -X POST http://127.0.0.1:8765/scan -o /tmp/out.pdf && file /tmp/out.pdf