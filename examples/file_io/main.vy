/// File I/O example in Veyra
import std.fs
import std.string

fn main() -> Int {
    let path = "/tmp/veyra_file_io_example.txt"
    let ok = write_file(path, "Veyra File I/O Works!\n")
    if !ok {
        print("Failed to write file")
        return 1
    }
    let content = read_file(path)
    print(str_trim(content))
    remove_file(path)
    return 0
}
