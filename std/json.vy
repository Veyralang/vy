/// Veyra Standard Library: JSON Encoding & Decoding

extern "C" fn vy_json_escape(s: String) -> String
extern "C" fn vy_json_get_string(json: String, key: String) -> String
extern "C" fn vy_json_get_int(json: String, key: String) -> Int
extern "C" fn vy_json_get_bool(json: String, key: String) -> Bool

/// Escapes a string for safe inclusion inside a JSON string literal.
pub fn json_escape(s: String) -> String {
    return vy_json_escape(s)
}

/// Extracts a string field by key from a JSON object string.
pub fn json_get_string(json: String, key: String) -> String {
    return vy_json_get_string(json, key)
}

/// Extracts an integer field by key from a JSON object string.
pub fn json_get_int(json: String, key: String) -> Int {
    return vy_json_get_int(json, key)
}

/// Extracts a boolean field by key from a JSON object string.
pub fn json_get_bool(json: String, key: String) -> Bool {
    return vy_json_get_bool(json, key)
}

/// Formats a key-value string pair as a JSON object `{"key":"val"}`.
pub fn json_kv_str(key: String, val: String) -> String {
    return "{\"" + json_escape(key) + "\":\"" + json_escape(val) + "\"}"
}
