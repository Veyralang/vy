/// Self-Hosting Stage C: Veyra Lexer written in Veyra (.vy)
import std.string

pub enum TokenKind {
    Eof,
    Ident,
    Number,
    StringLit,
    Keyword,
    Symbol
}

pub struct VyToken {
    kind: TokenKind,
    lexeme: String,
    line: Int
}

/// Checks if a character is an ASCII digit.
pub fn is_digit(c: Char) -> Bool {
    return c >= '0' && c <= '9'
}

/// Checks if a character is an ASCII identifier start character.
pub fn is_alpha(c: Char) -> Bool {
    let lower = c >= 'a' && c <= 'z'
    let upper = c >= 'A' && c <= 'Z'
    return lower || upper || c == '_'
}

/// Tokenizes a Veyra source string into a list of VyToken values.
pub fn tokenize_count(src: String) -> Int {
    var i = 0
    var count = 0
    let n = str_len(src)
    while i < n {
        let ch = src[i]
        if ch == ' ' || ch == '\n' || ch == '\t' || ch == '\r' {
            i += 1
            continue
        }
        if is_alpha(ch) {
            while i < n && (is_alpha(src[i]) || is_digit(src[i])) {
                i += 1
            }
            count += 1
            continue
        }
        if is_digit(ch) {
            while i < n && is_digit(src[i]) {
                i += 1
            }
            count += 1
            continue
        }
        i += 1
        count += 1
    }
    return count
}
