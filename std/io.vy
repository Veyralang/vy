/// Veyra Standard Library: Standard I/O

extern "C" fn vy_print_raw(s: String)
extern "C" fn vy_eprint_str(s: String)
extern "C" fn vy_io_read_line() -> String

/// Prints a string without a trailing newline.
pub fn write_stdout(s: String) {
    vy_print_raw(s)
}

/// Prints a line to standard error.
pub fn eprintln(s: String) {
    vy_eprint_str(s)
}

/// Reads a line from standard input.
pub fn read_line() -> String {
    return vy_io_read_line()
}
