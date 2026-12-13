/// Veyra Standard Library: Environment & Process

extern "C" fn vy_env_get(name: String) -> String
extern "C" fn vy_env_set(name: String, val: String) -> Bool
extern "C" fn vy_process_exec(cmd: String) -> Int

/// Returns the value of environment variable `name`, or "" if unset.
pub fn env_get(name: String) -> String {
    return vy_env_get(name)
}

/// Sets environment variable `name` to `val`.
pub fn env_set(name: String, val: String) -> Bool {
    return vy_env_set(name, val)
}

/// Executes a shell command and returns its status code.
pub fn exec_cmd(cmd: String) -> Int {
    return vy_process_exec(cmd)
}
