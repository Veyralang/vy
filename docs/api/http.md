# Module `http.vy`

## `struct HttpRequest`

| Field | Type |
|---|---|
| `method` | `String` |
| `path` | `String` |
| `body` | `String` |
| `raw` | `String` |

## `fn parse_http_request(raw: String) -> HttpRequest`

Parses a raw HTTP/1.1 request string into an HttpRequest struct.

## `fn http_text_response(status: Int, body: String) -> String`

Builds an HTTP/1.1 plain-text response.

## `fn http_json_response(status: Int, json_body: String) -> String`

Builds an HTTP/1.1 JSON response.

## `fn http_get(url: String) -> String`

Performs a blocking HTTP/1.1 GET request to an `http://` URL.

