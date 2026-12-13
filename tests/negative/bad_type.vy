// Negative test: type mismatch must fail `veyra check`
fn main() -> Int {
    let x: Int = "not an integer"
    return x
}
