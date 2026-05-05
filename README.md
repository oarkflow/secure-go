# Secure Go SDK And Demo

`secure-go` owns the Go SDK and browser demo for Secure HTTP. The core protocol, crypto, config, manifest, browser contracts, and Node server SDK live in the sibling core module `github.com/oarkflow/secure-http`.

## What Lives Here

- `fiber/server` and `fiber/middleware`: Fiber runtime, middleware, browser bootstrap helpers, and demo route helpers.
- `stdlib`: `net/http` adapter that wraps the core `secure-http` transport.
- `examples/fiber-basic`: minimal Fiber server showing how to mount a secured API.
- `examples/react-app`: React/Vite todo demo plus WASM bridge entrypoint and backend sample.

## Local Development With Core

When changing both repos together, create a local Go workspace from `~/Projects`:

```bash
cd ~/Projects
go work init ./secure-http ./secure-go
```

That keeps `secure-go` consuming your local `secure-http` checkout without committing a release-only `replace` directive. For one-off debugging, an equivalent temporary `replace` in this repo is:

```go
replace github.com/oarkflow/secure-http => ../secure-http
```

Remove temporary replaces before publishing.

## Checks

```bash
go test ./...
make wasm
make run-server
```

## Minimal Fiber Example

Run the small server-only example:

```bash
go run ./examples/fiber-basic
```

It registers a secured `/api/echo` route with the reusable Fiber runtime. The in-memory config is intentionally development-only; use `examples/react-app/config.production.json` as the stricter deployment template.

For the React demo:

```bash
cd examples/react-app
npm install
npm run build
npm run test:e2e
```
