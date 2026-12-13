/// HTTP/1.1 Server example in Veyra
import std.net
import std.http

fn main() -> Int {
    let port = 18080
    let server_fd = tcp_listen("127.0.0.1", port)
    if server_fd < 0 {
        print("Failed to bind port")
        return 1
    }
    print("Veyra HTTP server listening on http://127.0.0.1:18080")
    var running = true
    while running {
        let client_fd = tcp_accept(server_fd)
        if client_fd < 0 {
            continue
        }
        let raw = tcp_read(client_fd, 4096)
        let req = parse_http_request(raw)
        var resp = http_text_response(200, "Hello from Veyra HTTP Server!\n")
        if req.path == "/health" {
            resp = http_json_response(200, "{\"status\":\"ok\",\"language\":\"Veyra\"}")
        } else if req.path == "/shutdown" {
            resp = http_text_response(200, "Shutting down\n")
            running = false
        }
        tcp_write(client_fd, resp)
        tcp_close(client_fd)
    }
    tcp_close(server_fd)
    return 0
}
