// Negative test: assigning to immutable `let` must fail `veyra check`
fn main() -> Int {
    let x = 10
    x = 20
    return x
}
