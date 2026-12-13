/// Veyra Standard Library: TCP Networking

extern "C" fn vy_tcp_listen(host: String, port: Int) -> Int
extern "C" fn vy_tcp_accept(server_fd: Int) -> Int
extern "C" fn vy_tcp_connect(host: String, port: Int) -> Int
extern "C" fn vy_tcp_read(fd: Int, max_bytes: Int) -> String
extern "C" fn vy_tcp_write(fd: Int, data: String) -> Int
extern "C" fn vy_tcp_close(fd: Int)

/// Listens on `host:port` and returns a socket file descriptor (or -1 on error).
pub fn tcp_listen(host: String, port: Int) -> Int {
    return vy_tcp_listen(host, port)
}

/// Accepts an incoming connection on `server_fd`.
pub fn tcp_accept(server_fd: Int) -> Int {
    return vy_tcp_accept(server_fd)
}

/// Connects to `host:port` via TCP and returns a socket descriptor.
pub fn tcp_connect(host: String, port: Int) -> Int {
    return vy_tcp_connect(host, port)
}

/// Reads up to `max_bytes` from socket `fd`.
pub fn tcp_read(fd: Int, max_bytes: Int) -> String {
    return vy_tcp_read(fd, max_bytes)
}

/// Writes `data` to socket `fd` and returns bytes written.
pub fn tcp_write(fd: Int, data: String) -> Int {
    return vy_tcp_write(fd, data)
}

/// Closes socket `fd`.
pub fn tcp_close(fd: Int) {
    vy_tcp_close(fd)
}
