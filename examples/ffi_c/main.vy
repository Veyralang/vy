/// C ABI Foreign-Function Interface (FFI) example in Veyra
extern "C" fn getpid() -> I32

fn main() -> Int {
    let pid = getpid()
    print("Current process PID from C FFI getpid():")
    print(pid)
    return 0
}
