import std.core
import std.string

fn main() {
    var n: Int = 100000
    if args_count() > 1 {
        n = parse_int(args_get(1))
    }
    var total: Int = 0
    let needle = "veyra"
    for i in 0..n {
        let s = "lang:" + to_string(i) + ":veyra"
        if str_contains(s, needle) {
            total = total + len(s)
        }
    }
    println(total)
}
