# Module `string.vy`

## `fn str_len(s: String) -> Int`

Returns the byte length of `s`.

## `fn str_contains(haystack: String, needle: String) -> Bool`

Returns true if `haystack` contains `needle`.

## `fn str_starts_with(s: String, prefix: String) -> Bool`

Returns true if `s` starts with `prefix`.

## `fn str_ends_with(s: String, suffix: String) -> Bool`

Returns true if `s` ends with `suffix`.

## `fn str_substr(s: String, start: Int, length: Int) -> String`

Returns a substring starting at `start` with length `length`.

## `fn str_trim(s: String) -> String`

Trims leading and trailing ASCII whitespace from `s`.

## `fn parse_int(s: String) -> Int`

Parses a base-10 integer from `s`.

## `fn parse_float(s: String) -> Float`

Parses a floating-point number from `s`.

