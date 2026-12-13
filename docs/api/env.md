# Module `env.vy`

## `fn env_get(name: String) -> String`

Returns the value of environment variable `name`, or "" if unset.

## `fn env_set(name: String, val: String) -> Bool`

Sets environment variable `name` to `val`.

## `fn exec_cmd(cmd: String) -> Int`

Executes a shell command and returns its status code.

