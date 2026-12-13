# Module `net.vy`

## `fn tcp_listen(host: String, port: Int) -> Int`

Listens on `host:port` and returns a socket file descriptor (or -1 on error).

## `fn tcp_accept(server_fd: Int) -> Int`

Accepts an incoming connection on `server_fd`.

## `fn tcp_connect(host: String, port: Int) -> Int`

Connects to `host:port` via TCP and returns a socket descriptor.

## `fn tcp_read(fd: Int, max_bytes: Int) -> String`

Reads up to `max_bytes` from socket `fd`.

## `fn tcp_write(fd: Int, data: String) -> Int`

Writes `data` to socket `fd` and returns bytes written.

## `fn tcp_close(fd: Int) -> Void`

Closes socket `fd`.

