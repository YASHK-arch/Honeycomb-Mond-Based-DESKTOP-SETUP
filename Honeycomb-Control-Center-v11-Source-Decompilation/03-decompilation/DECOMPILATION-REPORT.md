# Honeycomb.exe v11 — reverse-engineering / decompilation package

## What this executable actually is

The v11 executable is a **Go** Windows executable, not a C# or Rust executable.
The embedded Go build metadata reports:

- Go: `go1.23.2`
- GOOS: `windows`
- GOARCH: `amd64`
- compiler: `gc`
- CGO_ENABLED: `0`
- build mode: `exe`
- linker flags: `-ldflags="-s -w"`

Therefore there is **no original C# or Rust source for this particular executable**. The original implementation language is Go.

## Exact source

`../01-original-source/main.go` is the source file that was packaged with the v11 build in the working project ZIP. It is the most accurate representation of the original source and should be preferred over reverse-engineered output.

## Reverse-engineered artifacts

This folder contains:

- `strings-ascii.txt` — printable strings recovered from the PE.
- `strings-utf16le.txt` — best-effort UTF-16LE strings.
- `recovered-go-symbols.txt` — Go/runtime symbol-like strings recoverable from the stripped binary.
- `x86-64-disassembly.txt` — machine-code disassembly generated from the PE.

The binary was linked with `-s -w`, so normal Go symbol/debug information was stripped. Consequently, a true source-level decompilation cannot reproduce the original Go source exactly from the EXE alone.

## Important distinction

`main.go` is original source from the build package.
The files under `03-decompilation` are reverse-engineering artifacts generated from the compiled EXE. They are not claimed to be the compiler's original source.
