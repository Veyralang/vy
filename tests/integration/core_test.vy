/// Core language integration tests
struct Vec2 {
    x: Int,
    y: Int
}

impl Vec2 {
    fn dot(self, other: Vec2) -> Int {
        return self.x * other.x + self.y * other.y
    }
}

enum Status {
    Ok(Int),
    Err(String)
}

fn identity<T>(v: T) -> T {
    return v
}

test "variables and arithmetic" {
    let a = 10
    var b = 20
    b += 12
    assert(a + b == 42, "10 + 32 should be 42")
}

test "structs and methods" {
    let v1 = Vec2 { x: 3, y: 4 }
    let v2 = Vec2 { x: 2, y: 5 }
    assert(v1.dot(v2) == 26, "dot product should be 26")
}

test "enums and match" {
    let s = Status.Ok(99)
    var out = 0
    match s {
        Status.Ok(code) => {
            out = code
        }
        Status.Err(_msg) => {
            out = -1
        }
    }
    assert(out == 99, "match should extract 99")
}

test "arrays and loops" {
    let nums = [1, 2, 3, 4]
    var sum = 0
    for n in nums {
        sum += n
    }
    assert(sum == 10, "sum of [1,2,3,4] should be 10")
    var rsum = 0
    for i in 0..5 {
        rsum += i
    }
    assert(rsum == 10, "sum of 0..5 should be 10")
}

test "generics" {
    let x = identity(123)
    let s = identity("veyra")
    assert(x == 123, "generic Int identity")
    assert(s == "veyra", "generic String identity")
}
