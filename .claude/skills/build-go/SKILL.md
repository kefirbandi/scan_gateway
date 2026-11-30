---
name: build-go
description: Build the Go scan-gateway binaries for both Linux (amd64) and Windows (amd64). Use when the user asks to "compile go", "build the go exec", "rebuild binaries", or wants fresh `dist/scan-gateway-*` artifacts after touching any Go code, `go.mod` or the `Makefile`.
---

# Build scan-gateway

Cross-compile scan-gateway for Linux and Windows in one shot.

## Steps

1. Run the build:
   ```sh
   make all
   ```
2. Report the resulting binary sizes:
   ```sh
   ls -lh dist/
   ```
3. If `make` reports compilation errors, fix them in the relevant `*.go` file and rerun — do not skip errors or use `-ldflags` workarounds.

## Notes

- Both targets are produced by `Makefile` (`build-linux`, `build-windows`) with `-ldflags="-s -w"` already applied — strip flags are baked in, no extra args needed.
- Output paths: `dist/scan-gateway-linux-amd64` and `dist/scan-gateway-windows-amd64.exe`.
- Expected size is ~5 MB per binary; significantly larger means something pulled in an unintended dependency — investigate before shipping.
- Do not commit the `dist/` directory; it's build output.
