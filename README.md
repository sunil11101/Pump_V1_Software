# README

## About

This is the official Wails React template.

You can configure the project by editing `wails.json`. More information about the project settings can be found
here: https://wails.io/docs/reference/project-config

## Live Development

To run in live development mode, run `wails dev` in the project directory. This will run a Vite development
server that will provide very fast hot reload of your frontend changes. If you want to develop in a browser
and have access to your Go methods, there is also a dev server that runs on http://localhost:34115. Connect
to this in your browser, and you can call your Go code from devtools.

## Building

To build a redistributable, production mode package, use `wails build`.

### macOS
Run the following command to build for macOS:
```bash
wails build -platform darwin/amd64
# Or for Apple Silicon (M1/M2/M3):
wails build -platform darwin/arm64
# To build a universal binary (both architectures):
wails build -platform darwin/universal
```

### Windows
You can cross-compile for Windows from macOS by ensuring the `mingw-w64` toolchain is installed (e.g., `brew install mingw-w64`). Then run:
```bash
# 64-bit (recommended)
wails build -platform windows/amd64

# 32-bit (for older or legacy Windows systems)
wails build -platform windows/386
```

> **Note for 32-bit builds:** The `mingw-w64` toolchain supports both targets. If the build fails with a linker error, ensure the 32-bit cross-compiler is available:
> ```bash
> # macOS (Homebrew)
> brew install mingw-w64
>
> # Then build with the i686 compiler explicitly
> CC=i686-w64-mingw32-gcc wails build -platform windows/386
> ```
> On a native Windows machine, install the [Go 386 toolchain](https://go.dev/dl/) and run:
> ```bash
> wails build -platform windows/386
> ```

### Linux
To build for Linux (note that cross-compiling to Linux from macOS requires Docker or specialized CGO cross-compilation toolchains, so it is often easiest done natively on a Linux machine/VM):
```bash
wails build -platform linux/amd64
```
## Project structure

This Wails project follows a typical layout combining a Go backend and a frontend app. Key files and folders:

- backend/go.mod, go.sum - Go module files for the backend.
- backend/main.go - Application entry point (Wails setup and lifecycle).
- frontend/ - Frontend application (e.g., Svelte, React, Vue) source and build config.
- wails.json - Wails project configuration (bindings, build targets, assets).
- build/ or dist/ - Bundled frontend assets produced by the frontend build.
- pkg/ or internal/ - Optional Go packages used by the backend logic.
- scripts/ - Build and helper scripts (optional).

Notes:
- Keep frontend and backend concerns separated: frontend handles UI, backend handles business logic and native integrations via Wails bindings.
- Use `wails build` for production builds and `wails dev` during development so the frontend and backend are automatically wired.

If your project uses a different frontend framework or custom layout, adapt the folders above accordingly.
