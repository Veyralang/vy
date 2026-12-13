/// Veyra Standard Library: String Utilities

extern "C" fn vy_str_len(s: String) -> Int
extern "C" fn vy_str_contains(haystack: String, needle: String) -> Bool
extern "C" fn vy_str_starts_with(s: String, prefix: String) -> Bool
extern "C" fn vy_str_ends_with(s: String, suffix: String) -> Bool
extern "C" fn vy_str_substr(s: String, start: Int, len: Int) -> String
extern "C" fn vy_str_trim(s: String) -> String
extern "C" fn vy_str_to_int(s: String) -> Int
extern "C" fn vy_str_to_float(s: String) -> Float

/// Returns the byte length of `s`.
pub fn str_len(s: String) -> Int {
    return vy_str_len(s)
}

/// Returns true if `haystack` contains `needle`.
pub fn str_contains(haystack: String, needle: String) -> Bool {
    return vy_str_contains(haystack, needle)
}

/// Returns true if `s` starts with `prefix`.
pub fn str_starts_with(s: String, prefix: String) -> Bool {
    return vy_str_starts_with(s, prefix)
}

/// Returns true if `s` ends with `suffix`.
pub fn str_ends_with(s: String, suffix: String) -> Bool {
    return vy_str_ends_with(s, suffix)
}

/// Returns a substring starting at `start` with length `length`.
pub fn str_substr(s: String, start: Int, length: Int) -> String {
    return vy_str_substr(s, start, length)
}

/// Trims leading and trailing ASCII whitespace from `s`.
pub fn str_trim(s: String) -> String {
    return vy_str_trim(s)
}

/// Parses a base-10 integer from `s`.
pub fn parse_int(s: String) -> Int {
    return vy_str_to_int(s)
}

/// Parses a floating-point number from `s`.
pub fn parse_float(s: String) -> Float {
    return vy_str_to_float(s)
}
