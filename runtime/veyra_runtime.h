#ifndef VEYRA_RUNTIME_H
#define VEYRA_RUNTIME_H

#include <stdbool.h>
#include <stdint.h>
#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct vy_string {
    int64_t len;
    char* data;
} vy_string_t;

typedef struct vy_array {
    int64_t len;
    int64_t cap;
    int64_t* items;
} vy_array_t;

/* Lifecycle */
void vy_runtime_init(int argc, char** argv);
void vy_runtime_shutdown(void);
void* vy_alloc(size_t size);
int64_t vy_mem_total_allocs(void);
int64_t vy_mem_total_bytes(void);

/* CLI Args */
int64_t vy_args_count(void);
vy_string_t* vy_args_get(int64_t idx);

/* Strings */
vy_string_t* vy_str_from_cstr(const char* s);
vy_string_t* vy_str_concat(vy_string_t* a, vy_string_t* b);
bool vy_str_eq(vy_string_t* a, vy_string_t* b);
int64_t vy_str_len(vy_string_t* s);
char vy_str_char_at(vy_string_t* s, int64_t idx);
bool vy_str_contains(vy_string_t* haystack, vy_string_t* needle);
bool vy_str_starts_with(vy_string_t* s, vy_string_t* prefix);
bool vy_str_ends_with(vy_string_t* s, vy_string_t* suffix);
vy_string_t* vy_str_substr(vy_string_t* s, int64_t start, int64_t len);
vy_string_t* vy_str_trim(vy_string_t* s);
const char* vy_str_cstr(vy_string_t* s);
vy_string_t* vy_int_to_str(int64_t v);
vy_string_t* vy_float_to_str(double v);
vy_string_t* vy_bool_to_str(bool v);
int64_t vy_str_to_int(vy_string_t* s);
double vy_str_to_float(vy_string_t* s);

/* Arrays */
vy_array_t* vy_array_new(int64_t cap);
vy_array_t* vy_array_from(const int64_t* items, int64_t count);
int64_t vy_array_len(vy_array_t* arr);
void vy_array_push(vy_array_t* arr, int64_t val);
int64_t vy_array_get(vy_array_t* arr, int64_t idx);
void vy_array_set(vy_array_t* arr, int64_t idx, int64_t val);

/* I/O & Assertions */
void vy_println_str(vy_string_t* s);
void vy_println_int(int64_t v);
void vy_println_float(double v);
void vy_println_bool(bool v);
void vy_println_char(char c);
void vy_print_raw(vy_string_t* s);
void vy_eprint_str(vy_string_t* s);
vy_string_t* vy_io_read_line(void);
void vy_assert(bool cond, vy_string_t* msg);
void vy_panic(vy_string_t* msg);

/* Inline Fast-Path Helpers (C11) */
static inline int64_t vy_str_len_inline(const vy_string_t* s) {
    return s ? s->len : 0;
}

static inline char vy_str_char_at_inline(const vy_string_t* s, int64_t idx) {
    if (!s || idx < 0 || idx >= s->len) {
        return vy_str_char_at((vy_string_t*)s, idx);
    }
    return s->data[idx];
}

static inline int64_t vy_array_len_inline(const vy_array_t* arr) {
    return arr ? arr->len : 0;
}

static inline int64_t vy_array_get_unchecked(const vy_array_t* arr, int64_t idx) {
    return arr->items[idx];
}

static inline int64_t vy_array_get_inline(const vy_array_t* arr, int64_t idx) {
    if (!arr || idx < 0 || idx >= arr->len) {
        return vy_array_get((vy_array_t*)arr, idx);
    }
    return arr->items[idx];
}

static inline void vy_array_set_inline(vy_array_t* arr, int64_t idx, int64_t val) {
    if (!arr || idx < 0 || idx >= arr->len) {
        vy_array_set(arr, idx, val);
        return;
    }
    arr->items[idx] = val;
}

/* Filesystem */
vy_string_t* vy_fs_read_file(vy_string_t* path);
bool vy_fs_write_file(vy_string_t* path, vy_string_t* content);
bool vy_fs_append_file(vy_string_t* path, vy_string_t* content);
bool vy_fs_exists(vy_string_t* path);
bool vy_fs_remove(vy_string_t* path);
bool vy_fs_mkdir(vy_string_t* path);

/* Environment & Process */
vy_string_t* vy_env_get(vy_string_t* name);
bool vy_env_set(vy_string_t* name, vy_string_t* val);
void vy_process_exit(int64_t code);
int64_t vy_process_exec(vy_string_t* cmd);

/* Time */
int64_t vy_time_now_ms(void);
void vy_time_sleep_ms(int64_t ms);

/* Math */
int64_t vy_math_abs_int(int64_t x);
double vy_math_abs_float(double x);
double vy_math_sqrt(double x);
double vy_math_pow(double base, double exp);
double vy_math_floor(double x);
double vy_math_ceil(double x);

/* JSON helpers */
vy_string_t* vy_json_escape(vy_string_t* s);
vy_string_t* vy_json_get_string(vy_string_t* json, vy_string_t* key);
int64_t vy_json_get_int(vy_string_t* json, vy_string_t* key);
bool vy_json_get_bool(vy_string_t* json, vy_string_t* key);

/* Networking (POSIX TCP & HTTP/1.1) */
int64_t vy_tcp_listen(vy_string_t* host, int64_t port);
int64_t vy_tcp_accept(int64_t server_fd);
int64_t vy_tcp_connect(vy_string_t* host, int64_t port);
vy_string_t* vy_tcp_read(int64_t fd, int64_t max_bytes);
int64_t vy_tcp_write(int64_t fd, vy_string_t* data);
void vy_tcp_close(int64_t fd);
vy_string_t* vy_http_parse_method(vy_string_t* req);
vy_string_t* vy_http_parse_path(vy_string_t* req);
vy_string_t* vy_http_parse_body(vy_string_t* req);
vy_string_t* vy_http_build_response(int64_t status, vy_string_t* content_type, vy_string_t* body);
vy_string_t* vy_http_get(vy_string_t* url);

#ifdef __cplusplus
}
#endif

#endif /* VEYRA_RUNTIME_H */
