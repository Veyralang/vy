/// CLI App example in Veyra
import std.core
import std.string

fn main() -> Int {
    let argc = args_count()
    print("Veyra CLI Example")
    print("Arguments received:")
    print(argc)
    for i in 0..argc {
        print(args_get(i))
    }
    return 0
}
