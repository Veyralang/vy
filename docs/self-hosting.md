# Veyra Self-Hosting Plan

Veyra follows a 6-stage self-hosting progression:

- **Stage A (Bootstrap — Complete)**: Go-based bootstrap compiler (`bootstrap/`) targeting C11 (`gcc`) + `runtime/veyra_runtime.c`.
- **Stage B (Language Maturity — In Progress)**: Structs, enums, pattern matching, arrays, strings, file I/O, and modules are implemented. Maps, closures with captures, and richer error types are next.
- **Stage C (Compiler in Veyra — Started)**: `compiler/lexer.vy` and `compiler/main.vy` implement the initial Veyra lexer prototype in `.vy` and are verified by `tests/self_hosting/lexer_test.vy`.
- **Stage D (Bootstrap Verification — Planned)**: Compile the complete `compiler/*.vy` using the bootstrap compiler.
- **Stage E (Rebuild Verification — Planned)**: Rebuild `compiler/*.vy` using the Stage D binary and verify identical output across the full test suite.
- **Stage F (Ecosystem Migration — Planned)**: Migrate `fmt`, `lint`, `doc`, and package manager to `.vy`.
