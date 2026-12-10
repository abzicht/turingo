> This is an early version of the web-based Turingo.
> It is mostly written by Codex (AI).

# Turingo Web

A static browser interface for the Turingo Go package. The simulator is compiled to WebAssembly, so a loaded page runs entirely locally.

## Build and run

From the repository root:

```sh
make web
```

Then open `http://localhost:8000`. A web server is needed because browsers do not allow a WebAssembly module to be fetched from `file://`.

`make web` creates `static/build/turingo.wasm`, copies the matching Go runtime helper to `static/js/wasm_exec.js`, builds the Hugo site, and starts a local server. Re-run it after modifying the Go bridge or the Turingo package.

## Notes

- Add files using **+ File** and choose their names, or use **Upload files** to add several local program files at once. Use **Download files** to save all open virtual files as a ZIP archive. Uploads retain their file names and skip existing tabs. All open files are registered as virtual files, so an entry file can use standard `include filename.tm` directives.
- Programs stop after 100,000 steps by default, which can be adjusted in the interface.
- Pages in `content/examples/` are rendered with the same Hugo base template as the editor. Add a Markdown file there to publish another example.

Example pages can preload several named editor files with front matter:

```yaml
entryFile: main.tm
files:
  main.tm: |
    include helpers.tm
    main -> helper
  helpers.tm: |
    helper -> done
    done
```

Program files can also be loaded from paths under `content/` or `static/`:

```yaml
entryFile: main.tm
filePaths:
  main.tm: content/examples/programs/main.tm
  helpers.tm: static/programs/helpers.tm
includedirs:
  - lib
```

The keys in `filePaths` are the virtual filenames used by the editor and by `include` directives. Inline `files` and `filePaths` can be used together; a path takes precedence when both define the same virtual filename.
`includedirs` adds virtual directories searched by the parser when resolving `include` directives.
