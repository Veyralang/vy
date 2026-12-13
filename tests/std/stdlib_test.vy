/// Standard library integration tests
import std.string
import std.math
import std.fs
import std.json
import std.collections
import std.http

test "std.string operations" {
    assert(str_len("Veyra") == 5, "str_len")
    assert(str_contains("hello veyra", "veyra"), "str_contains")
    assert(str_starts_with("veyra.vy", "veyra"), "str_starts_with")
    assert(str_ends_with("veyra.vy", ".vy"), "str_ends_with")
    assert(str_trim("  hi  ") == "hi", "str_trim")
    assert(parse_int("42") == 42, "parse_int")
}

test "std.math operations" {
    assert(abs_int(-15) == 15, "abs_int")
    assert(min_int(3, 9) == 3, "min_int")
    assert(max_int(3, 9) == 9, "max_int")
}

test "std.fs operations" {
    let p = "/tmp/veyra_std_fs_test.txt"
    assert(write_file(p, "test-data"), "write_file")
    assert(file_exists(p), "file_exists")
    assert(read_file(p) == "test-data", "read_file")
    assert(remove_file(p), "remove_file")
}

test "std.json operations" {
    let j = "{\"name\":\"Veyra\",\"ver\":1,\"stable\":true}"
    assert(json_get_string(j, "name") == "Veyra", "json_get_string")
    assert(json_get_int(j, "ver") == 1, "json_get_int")
    assert(json_get_bool(j, "stable"), "json_get_bool")
}

test "std.collections operations" {
    let arr = [5, 10, 15]
    assert(sum_ints(arr) == 30, "sum_ints")
    assert(contains_int(arr, 10), "contains_int")
}

test "std.http parsing" {
    let raw = "GET /health HTTP/1.1\r\nHost: localhost\r\n\r\nhello"
    let req = parse_http_request(raw)
    assert(req.method == "GET", "http method")
    assert(req.path == "/health", "http path")
    assert(req.body == "hello", "http body")
}
