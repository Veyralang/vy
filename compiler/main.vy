/// Self-Hosting Stage C: Veyra Compiler Driver Prototype in Veyra (.vy)
import compiler.lexer

fn main() -> Int {
    let sample = "fn main() -> Int { return 42 }"
    let count = tokenize_count(sample)
    print("Veyra self-hosting lexer prototype tokenized tokens:")
    print(count)
    return 0
}
