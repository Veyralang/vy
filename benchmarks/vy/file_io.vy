import std.core
import std.string
import std.fs

fn main() {
    var iters: Int = 20
    if args_count() > 1 {
        iters = parse_int(args_get(1))
    }
    var chunk = "0123456789abcdef0123456789abcdef"
    for i in 0..10 {
        chunk = chunk + chunk
    }
    let path = "/tmp/veyra_bench_io.txt"
    var total: Int = 0
    for i in 0..iters {
        write_file(path, chunk)
        let data = read_file(path)
        total = total + len(data)
    }
    remove_file(path)
    println(total)
}
