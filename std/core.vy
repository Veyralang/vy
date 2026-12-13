/// Veyra Standard Library: Core Module
/// Provides fundamental runtime primitives and argument access.

extern "C" fn vy_args_count() -> Int
extern "C" fn vy_args_get(idx: Int) -> String
extern "C" fn vy_process_exit(code: Int)

/// Returns the number of command-line arguments passed to the program.
pub fn args_count() -> Int {
    return vy_args_count()
}

/// Returns the command-line argument at index `idx`.
pub fn args_get(idx: Int) -> String {
    return vy_args_get(idx)
}

/// Terminates the process immediately with the given exit code.
pub fn exit_with(code: Int) {
    vy_process_exit(code)
}
