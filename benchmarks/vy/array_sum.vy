import std.core
import std.string

fn main() {
    var n: Int = 1000000
    if args_count() > 1 {
        n = parse_int(args_get(1))
    }
    var arr: [Int] = []
    for i in 0..n {
        arr.push(i % 97)
    }
    var sum: Int = 0
    for r in 0..10 {
        for x in arr {
            sum = sum + x
        }
    }
    println(sum)
}
