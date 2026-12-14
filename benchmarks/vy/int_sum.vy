import std.core
import std.string

fn main() {
    var n: Int = 100000000
    if args_count() > 1 {
        n = parse_int(args_get(1))
    }
    var sum: Int = 0
    for i in 0..n {
        sum = sum + i
    }
    println(sum)
}
