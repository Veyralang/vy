// Negative test: missing return on non-Void function must fail `veyra check`
fn compute(x: Int) -> Int {
    if x > 0 {
        return x
    }
}
fn main() -> Int {
    return compute(1)
}
