import std.core
import std.string

fn fib(n: Int) -> Int {
    if n <= 1 {
        return n
    }
    return fib(n - 1) + fib(n - 2)
}

fn main() {
    var n: Int = 38
    if args_count() > 1 {
        n = parse_int(args_get(1))
    }
    println(fib(n))
}
