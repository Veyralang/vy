# Module `json.vy`

## `fn json_escape(s: String) -> String`

Escapes a string for safe inclusion inside a JSON string literal.

## `fn json_get_string(json: String, key: String) -> String`

Extracts a string field by key from a JSON object string.

## `fn json_get_int(json: String, key: String) -> Int`

Extracts an integer field by key from a JSON object string.

## `fn json_get_bool(json: String, key: String) -> Bool`

Extracts a boolean field by key from a JSON object string.

## `fn json_kv_str(key: String, val: String) -> String`

Formats a key-value string pair as a JSON object `{"key":"val"}`.

