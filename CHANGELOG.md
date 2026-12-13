# Changelog

All notable changes to Veyra will be documented in this file.

## [0.1.0] - 2026-12-13
### Added
- Initial Veyra bootstrap compiler (`bootstrap/`) supporting lexing, parsing, AST, name resolution, type checking, IR validation, and C11 native code generation.
- Veyra C11 Runtime (`runtime/veyra_runtime.c`, `runtime/veyra_runtime.h`) with memory tracking, strings, dynamic arrays, file I/O, environment, time, JSON helpers, and POSIX TCP/HTTP networking.
- Veyra Standard Library (`std/*.vy`) modules: `core`, `string`, `math`, `io`, `fs`, `env`, `time`, `json`, `net`, `http`, `testing`, `collections`.
- `veyra` CLI with `new`, `init`, `check`, `build`, `run`, `test`, `fmt`, `lint`, `doc`, `add`, `remove`, `update`, `clean`, `doctor`.
- Initial self-hosting compiler modules in `compiler/*.vy`.
- GitHub Actions CI workflows and Linguist `.gitattributes` configuration.
