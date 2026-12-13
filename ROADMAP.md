# Veyra Roadmap

## Stage 1 — Foundation (Completed in v0.1.0)
- Official repository layout, `.gitattributes` (Linguist configuration), license, and governance docs.
- Language specification (`SPECIFICATION.md`).
- CI/CD workflows for tests, linting, security, and docs.

## Stage 2 — Bootstrap Compiler (v0.1.0)
- Go-based bootstrap compiler (`bootstrap/`) with cleanly separated stages:
  - Source loader & span tracking
  - Lexer
  - Recursive-descent Parser & AST
  - Name resolution & symbol table
  - Static type checker & diagnostics
  - Typed IR & IR validator
  - C11 code generator
- Native executable compilation via `gcc` + `runtime/veyra_runtime.c`.

## Stage 3 — Core Language & Standard Library (v0.1.0)
- Primitives, `let`/`var`/`const`, functions, structs, enums, `match`, `if`/`else`, `while`, `for..in`, arrays `[T]`, optionals `T?`, generics, `extern "C" fn`.
- Genuine `.vy` standard library modules: `std.core`, `std.string`, `std.math`, `std.io`, `std.fs`, `std.env`, `std.time`, `std.json`, `std.net`, `std.http`, `std.testing`, `std.collections`.

## Stage 4 — Developer Tooling (v0.1.0)
- `veyra` CLI: `new`, `init`, `check`, `build`, `run`, `test`, `fmt`, `lint`, `doc`, `add`, `remove`, `update`, `clean`, `doctor`.
- `veyra.toml` manifest validation and local/git package management.

## Stage 5 — Concurrency, TLS, & Production Networking (In Progress)
- Multi-threaded task scheduler, channels, `async`/`await` state machines.
- OpenSSL TLS integration for HTTPS client/server.
- Full LSP server (`veyra lsp`).

## Stage 6 — Self-Hosting (In Progress)
- Stage A: Bootstrap compiler in Go -> C11 (Done).
- Stage B: Language maturity for compiler data structures (In Progress).
- Stage C: Lexer, parser, AST, and codegen written in `.vy` under `compiler/` (Started).
- Stage D & E: Bootstrap compilation of `compiler/` and stage-2 self-rebuild verification (Planned).
