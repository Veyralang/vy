/// Veyra Standard Library: Math Utilities

extern "C" fn vy_math_abs_int(x: Int) -> Int
extern "C" fn vy_math_abs_float(x: Float) -> Float
extern "C" fn vy_math_sqrt(x: Float) -> Float
extern "C" fn vy_math_pow(base: Float, exp: Float) -> Float
extern "C" fn vy_math_floor(x: Float) -> Float
extern "C" fn vy_math_ceil(x: Float) -> Float

pub const PI: Float = 3.141592653589793

/// Returns the absolute value of an integer.
pub fn abs_int(x: Int) -> Int {
    return vy_math_abs_int(x)
}

/// Returns the absolute value of a float.
pub fn abs_float(x: Float) -> Float {
    return vy_math_abs_float(x)
}

/// Returns the square root of `x`.
pub fn sqrt(x: Float) -> Float {
    return vy_math_sqrt(x)
}

/// Returns `base` raised to `exp`.
pub fn pow(base: Float, exp: Float) -> Float {
    return vy_math_pow(base, exp)
}

/// Returns the largest integer <= `x` as a Float.
pub fn floor(x: Float) -> Float {
    return vy_math_floor(x)
}

/// Returns the smallest integer >= `x` as a Float.
pub fn ceil(x: Float) -> Float {
    return vy_math_ceil(x)
}

/// Returns the minimum of two integers.
pub fn min_int(a: Int, b: Int) -> Int {
    if a < b {
        return a
    }
    return b
}

/// Returns the maximum of two integers.
pub fn max_int(a: Int, b: Int) -> Int {
    if a > b {
        return a
    }
    return b
}
