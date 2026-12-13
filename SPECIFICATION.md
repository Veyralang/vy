# Veyra Language Specification (v0.1.0)

> **Status:** Active Bootstrap Specification (v0.1.0)  
> **Official Name:** Veyra  
> **File Extension:** `.vy`  
> **CLI Executable:** `veyra`  

---

## 1. Overview

Veyra is a statically typed, general-purpose, systems-capable programming language designed for readability, native performance, and progressive self-hosting.

Veyra source files MUST use the `.vy` extension and UTF-8 encoding.

---

## 2. Lexical Structure

### 2.1 Comments
- Line comments: `// comment`
- Documentation comments: `/// doc comment` (attached to the following declaration for `veyra doc`)
- Block comments: `/* comment */`

### 2.2 Identifiers
```
ident := [a-zA-Z_][a-zA-Z0-9_]*
```

### 2.3 Keywords
```
fn      let     var     const   return  if      else
while   for     in      break   continue
struct  enum    impl    match   import  extern  pub
type    as      async   await   true    false   none
test
```

### 2.4 Literals
- **Integer**: `42`, `1_000_000`, `0xff`, `0b1010` (default type `Int`, 64-bit signed)
- **Float**: `3.14`, `1.0e-5` (default type `Float`, 64-bit IEEE 754)
- **String**: `"hello\n"` (supports `\n`, `\t`, `\r`, `\\`, `\"`, `\0`)
- **Char**: `'a'`, `'\n'`
- **Bool**: `true`, `false`
- **None**: `none`

---

## 3. Type System

### 3.1 Primitive Types
| Veyra Type | Description | C11 Representation |
|------------|-------------|--------------------|
| `Int` / `I64` | 64-bit signed integer | `int64_t` |
| `I8`, `I16`, `I32` | 8/16/32-bit signed integer | `int8_t`, `int16_t`, `int32_t` |
| `UInt` / `U64` | 64-bit unsigned integer | `uint64_t` |
| `U8`, `U16`, `U32` | 8/16/32-bit unsigned integer | `uint8_t`, `uint16_t`, `uint32_t` |
| `Float` / `F64` | 64-bit IEEE 754 float | `double` |
| `F32` | 32-bit IEEE 754 float | `float` |
| `Bool` | Boolean | `bool` |
| `Char` | Character / byte | `char` |
| `String` | Length-prefixed UTF-8 string | `vy_string_t*` |
| `Void` | Unit / no return value | `void` |
| `Ptr` | Opaque raw pointer (FFI) | `void*` |

### 3.2 Composite Types
- **Arrays**: `[T]` — dynamically sized homogeneous array (`vy_array_t*`).
- **Optionals**: `T?` — optional value, either a `T` or `none`.
- **Structures**: `struct Name { field: Type, ... }`.
- **Enumerations**: `enum Name { Variant, Variant(Type), ... }` (tagged unions).
- **Functions**: `fn(ParamTypes) -> ReturnType`.

### 3.3 Type Checking Rules
- Static type checking is enforced on all expressions, assignments, returns, and function calls.
- No implicit narrowing or arbitrary implicit conversions between incompatible types.
- Explicit conversions use `expr as TargetType` for numeric/primitive casts.
- `let` declares an immutable binding; `var` declares a mutable binding; `const` declares a compile-time/module-level constant.

---

## 4. Grammar Summary (EBNF)

```ebnf
program       := item* EOF ;
item          := import_decl
               | const_decl
               | struct_decl
               | enum_decl
               | impl_decl
               | extern_fn_decl
               | fn_decl
               | test_decl ;

import_decl   := "import" ident ( "." ident )* ;
const_decl    := "pub"? "const" ident ":" type "=" expr ;
struct_decl   := "pub"? "struct" ident generic_params? "{" field_list? "}" ;
enum_decl     := "pub"? "enum" ident generic_params? "{" variant_list? "}" ;
impl_decl     := "impl" ident "{" fn_decl* "}" ;
extern_fn_decl:= "extern" STRING? "fn" ident "(" param_list? ")" ( "->" type )? ;
fn_decl       := "pub"? "async"? "fn" ident generic_params? "(" param_list? ")" ( "->" type )? block ;
test_decl     := "test" STRING block ;

block         := "{" stmt* "}" ;
stmt          := let_stmt | var_stmt | return_stmt | if_stmt
               | while_stmt | for_stmt | match_stmt
               | "break" | "continue" | expr_stmt ;
```

---

## 5. Memory Management Model

Veyra v0.1.0 uses **runtime-managed heap allocation with deterministic scope/arena cleanup and C11 value semantics for primitives and structs**:
- Primitive values (`Int`, `Float`, `Bool`, `Char`) and small `struct`/`enum` values are passed by value on the stack.
- Heap-allocated `String` and `[T]` arrays are managed by the Veyra Runtime (`runtime/veyra_runtime.c`) using reference-counted / tracked allocations (`vy_alloc`, `vy_retain`, `vy_release`) with automatic cleanup on runtime shutdown and explicit helpers for FFI boundaries.
- File descriptors and network sockets are wrapped in runtime handles with explicit `.close()` methods and error-checked C runtime wrappers.

---

## 6. Foreign Function Interface (FFI)

Veyra supports C ABI interoperability via `extern "C" fn`:

```vy
extern "C" fn puts(s: Ptr) -> I32
```

Strings can be converted to C pointers via `cstr(s)` or runtime helpers. See [docs/ffi.md](docs/ffi.md) for type mappings and safety rules.
