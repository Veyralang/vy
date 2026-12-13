/// Veyra Standard Library: Testing Assertions

/// Asserts that `a == b` for integers.
pub fn assert_eq_int(a: Int, b: Int, msg: String) {
    assert(a == b, msg)
}

/// Asserts that `a == b` for strings.
pub fn assert_eq_str(a: String, b: String, msg: String) {
    assert(a == b, msg)
}

/// Asserts that `cond` is true.
pub fn assert_true(cond: Bool, msg: String) {
    assert(cond, msg)
}
