---
This is an early version of the web-based Turingo.
It is mostly written by Codex (AI).
---
# Turingo Web

A static browser interface for the Turingo Go package. The simulator is compiled to WebAssembly, so a loaded page runs entirely locally.

## Build and run

From the repository root:

```sh
./turingo-web/build.sh
cd turingo-web && python3 -m http.server
```

Then open `http://localhost:8000`. A web server is needed because browsers do not allow a WebAssembly module to be fetched from `file://`.

`build.sh` creates `turingo.wasm` and copies the matching Go runtime helper, `wasm_exec.js`. Re-run it after modifying the Go bridge or the Turingo package.

## Notes

- The runner accepts standard Turingo source that does not use `include`; browser-side source has no filesystem for included files.
- Programs stop after 100,000 steps by default, which can be adjusted in the interface.
