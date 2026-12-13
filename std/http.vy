/// Veyra Standard Library: HTTP/1.1 Client & Server Helpers

extern "C" fn vy_http_parse_method(req: String) -> String
extern "C" fn vy_http_parse_path(req: String) -> String
extern "C" fn vy_http_parse_body(req: String) -> String
extern "C" fn vy_http_build_response(status: Int, content_type: String, body: String) -> String
extern "C" fn vy_http_get(url: String) -> String

pub struct HttpRequest {
    method: String,
    path: String,
    body: String,
    raw: String
}

/// Parses a raw HTTP/1.1 request string into an HttpRequest struct.
pub fn parse_http_request(raw: String) -> HttpRequest {
    return HttpRequest {
        method: vy_http_parse_method(raw),
        path: vy_http_parse_path(raw),
        body: vy_http_parse_body(raw),
        raw: raw
    }
}

/// Builds an HTTP/1.1 plain-text response.
pub fn http_text_response(status: Int, body: String) -> String {
    return vy_http_build_response(status, "text/plain; charset=utf-8", body)
}

/// Builds an HTTP/1.1 JSON response.
pub fn http_json_response(status: Int, json_body: String) -> String {
    return vy_http_build_response(status, "application/json; charset=utf-8", json_body)
}

/// Performs a blocking HTTP/1.1 GET request to an `http://` URL.
pub fn http_get(url: String) -> String {
    return vy_http_get(url)
}
