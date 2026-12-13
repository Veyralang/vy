/// JSON API example in Veyra
import std.json

fn main() -> Int {
    let payload = json_kv_str("language", "Veyra")
    print("Encoded JSON:")
    print(payload)
    let lang = json_get_string(payload, "language")
    print("Decoded language:")
    print(lang)
    return 0
}
