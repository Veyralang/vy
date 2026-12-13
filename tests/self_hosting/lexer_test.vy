/// Self-hosting lexer tests
import compiler.lexer

test "self-hosting lexer token count" {
    let count = tokenize_count("fn main() -> Int { return 0 }")
    assert(count > 5, "should tokenize at least 6 tokens")
}
