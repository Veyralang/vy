import std.core
import std.string
import std.json

fn main() {
    var n: Int = 100000
    if args_count() > 1 {
        n = parse_int(args_get(1))
    }
    let payload = "{\"name\":\"Veyra\",\"version\":1,\"fast\":true}"
    var sum: Int = 0
    for i in 0..n {
        let name = json_get_string(payload, "name")
        let ver = json_get_int(payload, "version")
        if json_get_bool(payload, "fast") {
            sum = sum + ver + len(name)
        }
    }
    println(sum)
}
