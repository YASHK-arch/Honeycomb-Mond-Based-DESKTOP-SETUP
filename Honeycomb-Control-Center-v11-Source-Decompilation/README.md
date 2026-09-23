# Honeycomb Control Center v11 — Source + EXE + Reverse-Engineering Package

This package contains the v11 Honeycomb Control Center executable, the exact Go source shipped with that build, and reverse-engineering artifacts generated from the EXE.

## Contents

- `01-original-source/` — exact source/docs from the v11 build package.
- `02-executable/` — the v11 Windows executable and its package READMEs.
- `03-decompilation/` — strings, recovered Go symbol names, and x86-64 disassembly.
- `04-analysis/` — PE metadata and source inventory.
- `05-build-info/` — Go build metadata, file type, and SHA-256.

## Language clarification

The EXE is a **Go 1.23.2** executable. It is **not C# or Rust**, so there is no original C# or Rust source to include for this binary. The exact original source is `01-original-source/main.go`.

Because the EXE was built with `-s -w`, debug/symbol data was stripped. The included disassembly and recovered strings are therefore reverse-engineering artifacts, not a byte-for-byte reconstruction of the original source.
