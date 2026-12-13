# Veyra Foreign Function Interface (FFI)

Veyra supports calling C ABI functions directly via `extern "C" fn`:

```vy
extern "C" fn puts(s: Ptr) -> I32

fn main() -> Int {
    puts(cstr("Hello from C!"))
    return 0
}
```

## Type Mappings

| Veyra Type | C11 Type |
|---|---|
| `Int` / `I64` | `int64_t` |
| `I32` | `int32_t` |
| `UInt` / `U64` | `uint64_t` |
| `Float` / `F64` | `double` |
| `F32` | `float` |
| `Bool` | `bool` |
| `Char` | `char` |
| `Ptr` | `void*` |

## Safety Notes
- `cstr(s)` returns a `void*` pointing to the underlying null-terminated C string buffer owned by the Veyra runtime.
- Do not `free()` pointers returned by `cstr(s)`.
