# Veyra

**Veyra** is a statically typed, general-purpose, systems-capable programming language with `.vy` source files, a native C11-backed compiler, a runtime library, standard library modules, a CLI toolchain, and a progressive path toward full self-hosting.

> **Official Language Name:** Veyra  
> **Source Extension:** `.vy`  
> **CLI Executable:** `veyra`  
> **Initial Version:** `0.1.0`

---

## Feature Status

### Implemented (v0.1.0)
- **Bootstrap Compiler (`bootstrap/`)**: Go-based compiler with cleanly separated stages:
  - Source loader & module import resolution (`import std.io`, local modules, cycle detection)
  - Lexer with line/column spans and doc comments (`///`)
  - Recursive-descent Parser & AST
  - Name resolution, lexical scopes, static type checker & diagnostics
  - Typed IR & IR validation
  - C11 code generator compiled to native executables via `gcc`
- **Core Language**:
  - `let` (immutable), `var` (mutable), `const`
  - Primitives: `Int`, `I8`–`I64`, `UInt`, `U8`–`U64`, `Float`, `F32`, `F64`, `Bool`, `Char`, `String`, `Void`, `Ptr`
  - Functions, `struct`, `impl` methods, `enum` tagged unions, `match`, `if`/`else`, `while`, `for..in` (ranges & arrays), `[T]` arrays, generics (`fn id<T>(x: T) -> T`), `as` casts, `extern "C" fn` FFI, and `test "..."` blocks
- **Veyra Runtime (`runtime/`)**: C11 runtime with tracked heap allocations, strings, dynamic arrays, file I/O, environment/process, time, JSON helpers, and POSIX TCP/HTTP networking.
- **Veyra Standard Library (`std/`)**: `std.core`, `std.string`, `std.math`, `std.io`, `std.fs`, `std.env`, `std.time`, `std.json`, `std.net`, `std.http`, `std.testing`, `std.collections`.
- **CLI & Tooling (`veyra`)**: `new`, `init`, `check`, `build`, `run`, `test`, `fmt`, `lint`, `doc`, `add`, `remove`, `update`, `clean`, `doctor`.
- **Self-Hosting Stage C (Started)**: Initial Veyra-written lexer prototype in `compiler/lexer.vy` and `compiler/main.vy`, compiled and tested by the bootstrap compiler.

### Planned / In Progress
- Full `async`/`await` state-machine runtime and multi-threaded task scheduler
- OpenSSL TLS integration for HTTPS client/server
- Full Language Server Protocol (`veyra lsp`)
- Complete self-hosting compiler (`compiler/` parser, type checker, IR, and codegen in `.vy`)

---

## Quick Start

### Prerequisites
- Go 1.22+ (for building the bootstrap compiler)
- GCC (C11 compiler & linker)
- Linux x86-64 (tested); macOS / Windows toolchains planned and CI-configured

### Build the Toolchain

```bash
make build
./bin/veyra --version
./bin/veyra doctor
```

### Create and Run a Project

```bash
./bin/veyra new hello_world
cd hello_world
../bin/veyra check src/main.vy
../bin/veyra build src/main.vy
../bin/veyra run src/main.vy
../bin/veyra test
```

### Example (`src/main.vy`)

```vy
import std.io
import std.string

fn main() -> Int {
    print("Veyra 0.1.0 - Native Systems & General-Purpose Language")
    let greeting = "Hello from Veyra!"
    print(greeting)
    return 0
}
```

---

## Testing

```bash
make test   # Runs Go compiler unit tests, .vy test suites, and negative compiler tests
make fmt    # Checks .vy formatting
make lint   # Runs static lint checks on .vy files
make doc    # Generates Markdown API docs in docs/api/
```

---

## GitHub Language Recognition (Linguist)

This repository configures `.gitattributes` with `*.vy linguist-language=Veyra` and includes a proposed Linguist definition in [docs/linguist/veyra-linguist.yml](docs/linguist/veyra-linguist.yml). Note that GitHub's repository language bar requires upstream acceptance in `github-linguist/linguist`.

---

## License

MIT — see [LICENSE](LICENSE).
