#define _POSIX_C_SOURCE 200809L
#include "veyra_runtime.h"

#include <arpa/inet.h>
#include <ctype.h>
#include <errno.h>
#include <math.h>
#include <netdb.h>
#include <stdalign.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/types.h>
#include <time.h>
#include <unistd.h>

/* --- Chunked Bump Arena + Large Allocation Tracker --- */
#define VY_ARENA_BLOCK_SIZE (64u * 1024u)
#define VY_ARENA_LARGE_THRESHOLD (32u * 1024u)

typedef struct vy_arena_block {
    struct vy_arena_block* next;
    size_t used;
    size_t cap;
    alignas(16) unsigned char data[];
} vy_arena_block_t;

typedef struct vy_alloc_node {
    void* ptr;
    struct vy_alloc_node* next;
} vy_alloc_node_t;

static vy_arena_block_t* g_arena = NULL;
static vy_alloc_node_t* g_large_allocs = NULL;
static int64_t g_total_allocs = 0;
static int64_t g_total_bytes = 0;
static int64_t g_arena_blocks = 0;
static int g_argc = 0;
static char** g_argv = NULL;

static void vy_oom(void) {
    fprintf(stderr, "veyra runtime panic: out of memory\n");
    exit(1);
}

void vy_runtime_init(int argc, char** argv) {
    g_argc = argc;
    g_argv = argv;
    g_arena = NULL;
    g_large_allocs = NULL;
    g_total_allocs = 0;
    g_total_bytes = 0;
    g_arena_blocks = 0;
}

void vy_runtime_shutdown(void) {
    const char* mem_stats = getenv("VEYRA_MEM_STATS");
    if (mem_stats && mem_stats[0] == '1') {
        fprintf(stderr, "[veyra mem] allocs=%lld bytes=%lld blocks=%lld\n",
            (long long)g_total_allocs, (long long)g_total_bytes, (long long)g_arena_blocks);
    }
    vy_arena_block_t* blk = g_arena;
    while (blk) {
        vy_arena_block_t* next = blk->next;
        free(blk);
        blk = next;
    }
    g_arena = NULL;

    vy_alloc_node_t* cur = g_large_allocs;
    while (cur) {
        vy_alloc_node_t* next = cur->next;
        free(cur->ptr);
        free(cur);
        cur = next;
    }
    g_large_allocs = NULL;
}

static void* vy_alloc_uninit(size_t size) {
    if (size == 0) size = 1;
    if (size > SIZE_MAX - 15) vy_oom();
    size_t aligned = (size + 15u) & ~(size_t)15u;

    g_total_allocs++;
    g_total_bytes += (int64_t)aligned;

    if (aligned <= VY_ARENA_LARGE_THRESHOLD) {
        if (g_arena && g_arena->used + aligned <= g_arena->cap) {
            void* p = g_arena->data + g_arena->used;
            g_arena->used += aligned;
            return p;
        }
        size_t cap = VY_ARENA_BLOCK_SIZE;
        if (cap > SIZE_MAX - sizeof(vy_arena_block_t)) vy_oom();
        vy_arena_block_t* blk = (vy_arena_block_t*)malloc(sizeof(vy_arena_block_t) + cap);
        if (!blk) vy_oom();
        blk->next = g_arena;
        blk->used = aligned;
        blk->cap = cap;
        g_arena = blk;
        g_arena_blocks++;
        return blk->data;
    }

    void* p = malloc(aligned);
    if (!p) vy_oom();
    vy_alloc_node_t* node = (vy_alloc_node_t*)malloc(sizeof(vy_alloc_node_t));
    if (!node) {
        free(p);
        vy_oom();
    }
    node->ptr = p;
    node->next = g_large_allocs;
    g_large_allocs = node;
    return p;
}

void* vy_alloc(size_t size) {
    if (size == 0) size = 1;
    void* p = vy_alloc_uninit(size);
    memset(p, 0, size);
    return p;
}

int64_t vy_mem_total_allocs(void) {
    return g_total_allocs;
}

int64_t vy_mem_total_bytes(void) {
    return g_total_bytes;
}

/* --- CLI Args --- */
int64_t vy_args_count(void) {
    return (int64_t)g_argc;
}

vy_string_t* vy_args_get(int64_t idx) {
    if (idx < 0 || idx >= g_argc || !g_argv) {
        return vy_str_from_cstr("");
    }
    return vy_str_from_cstr(g_argv[idx]);
}

/* --- Strings --- */
static vy_string_t* vy_str_alloc_len(size_t len) {
    vy_string_t* str = (vy_string_t*)vy_alloc_uninit(sizeof(vy_string_t) + len + 1);
    str->len = (int64_t)len;
    str->data = (char*)(str + 1);
    str->data[len] = '\0';
    return str;
}

vy_string_t* vy_str_from_cstr(const char* s) {
    if (!s) s = "";
    size_t len = strlen(s);
    vy_string_t* str = vy_str_alloc_len(len);
    if (len > 0) memcpy(str->data, s, len);
    return str;
}

vy_string_t* vy_str_concat(vy_string_t* a, vy_string_t* b) {
    if (!a) a = vy_str_from_cstr("");
    if (!b) b = vy_str_from_cstr("");
    int64_t total = a->len + b->len;
    vy_string_t* out = vy_str_alloc_len((size_t)total);
    if (a->len > 0) memcpy(out->data, a->data, (size_t)a->len);
    if (b->len > 0) memcpy(out->data + a->len, b->data, (size_t)b->len);
    return out;
}

bool vy_str_eq(vy_string_t* a, vy_string_t* b) {
    if (a == b) return true;
    if (!a || !b) return false;
    if (a->len != b->len) return false;
    return memcmp(a->data, b->data, (size_t)a->len) == 0;
}

int64_t vy_str_len(vy_string_t* s) {
    return s ? s->len : 0;
}

char vy_str_char_at(vy_string_t* s, int64_t idx) {
    if (!s || idx < 0 || idx >= s->len) {
        vy_panic(vy_str_from_cstr("string index out of bounds"));
    }
    return s->data[idx];
}

bool vy_str_contains(vy_string_t* haystack, vy_string_t* needle) {
    if (!haystack || !needle) return false;
    if (needle->len == 0) return true;
    if (needle->len > haystack->len) return false;
    if (needle->len == 1) {
        return memchr(haystack->data, (unsigned char)needle->data[0], (size_t)haystack->len) != NULL;
    }
    return strstr(haystack->data, needle->data) != NULL;
}

bool vy_str_starts_with(vy_string_t* s, vy_string_t* prefix) {
    if (!s || !prefix || prefix->len > s->len) return false;
    return memcmp(s->data, prefix->data, (size_t)prefix->len) == 0;
}

bool vy_str_ends_with(vy_string_t* s, vy_string_t* suffix) {
    if (!s || !suffix || suffix->len > s->len) return false;
    return memcmp(s->data + (s->len - suffix->len), suffix->data, (size_t)suffix->len) == 0;
}

vy_string_t* vy_str_substr(vy_string_t* s, int64_t start, int64_t len) {
    if (!s || start < 0 || start >= s->len || len <= 0) {
        return vy_str_from_cstr("");
    }
    if (start + len > s->len) len = s->len - start;
    vy_string_t* out = vy_str_alloc_len((size_t)len);
    memcpy(out->data, s->data + start, (size_t)len);
    return out;
}

vy_string_t* vy_str_trim(vy_string_t* s) {
    if (!s || s->len == 0) return vy_str_from_cstr("");
    int64_t start = 0;
    while (start < s->len && isspace((unsigned char)s->data[start])) start++;
    int64_t end = s->len;
    while (end > start && isspace((unsigned char)s->data[end - 1])) end--;
    return vy_str_substr(s, start, end - start);
}

const char* vy_str_cstr(vy_string_t* s) {
    return s ? s->data : "";
}

vy_string_t* vy_int_to_str(int64_t v) {
    char buf[32];
    char* end = buf + sizeof(buf);
    char* p = end;
    uint64_t uv = (v < 0) ? (uint64_t)(-(v + 1)) + 1u : (uint64_t)v;
    do {
        *--p = (char)('0' + (uv % 10u));
        uv /= 10u;
    } while (uv != 0);
    if (v < 0) *--p = '-';
    size_t len = (size_t)(end - p);
    vy_string_t* out = vy_str_alloc_len(len);
    memcpy(out->data, p, len);
    return out;
}

vy_string_t* vy_float_to_str(double v) {
    char buf[64];
    snprintf(buf, sizeof(buf), "%g", v);
    return vy_str_from_cstr(buf);
}

vy_string_t* vy_bool_to_str(bool v) {
    return vy_str_from_cstr(v ? "true" : "false");
}

int64_t vy_str_to_int(vy_string_t* s) {
    if (!s || !s->data) return 0;
    return (int64_t)strtoll(s->data, NULL, 10);
}

double vy_str_to_float(vy_string_t* s) {
    if (!s || !s->data) return 0.0;
    return strtod(s->data, NULL);
}

/* --- Arrays --- */
vy_array_t* vy_array_new(int64_t cap) {
    if (cap < 4) cap = 4;
    vy_array_t* arr = (vy_array_t*)vy_alloc_uninit(sizeof(vy_array_t));
    arr->len = 0;
    arr->cap = cap;
    arr->items = (int64_t*)vy_alloc_uninit((size_t)cap * sizeof(int64_t));
    return arr;
}

vy_array_t* vy_array_from(const int64_t* items, int64_t count) {
    vy_array_t* arr = vy_array_new(count > 4 ? count : 4);
    arr->len = count;
    if (count > 0 && items) {
        memcpy(arr->items, items, (size_t)count * sizeof(int64_t));
    }
    return arr;
}

int64_t vy_array_len(vy_array_t* arr) {
    return arr ? arr->len : 0;
}

void vy_array_push(vy_array_t* arr, int64_t val) {
    if (!arr) return;
    if (arr->len >= arr->cap) {
        int64_t new_cap = arr->cap * 2;
        if (new_cap < 4) new_cap = 4;
        int64_t* new_items = (int64_t*)vy_alloc_uninit((size_t)new_cap * sizeof(int64_t));
        if (arr->len > 0) {
            memcpy(new_items, arr->items, (size_t)arr->len * sizeof(int64_t));
        }
        arr->items = new_items;
        arr->cap = new_cap;
    }
    arr->items[arr->len++] = val;
}

int64_t vy_array_get(vy_array_t* arr, int64_t idx) {
    if (!arr || idx < 0 || idx >= arr->len) {
        vy_panic(vy_str_from_cstr("array index out of bounds"));
    }
    return arr->items[idx];
}

void vy_array_set(vy_array_t* arr, int64_t idx, int64_t val) {
    if (!arr || idx < 0 || idx >= arr->len) {
        vy_panic(vy_str_from_cstr("array index out of bounds"));
    }
    arr->items[idx] = val;
}

/* --- I/O & Assertions --- */
void vy_println_str(vy_string_t* s) {
    printf("%s\n", s ? s->data : "");
}

void vy_println_int(int64_t v) {
    printf("%lld\n", (long long)v);
}

void vy_println_float(double v) {
    printf("%g\n", v);
}

void vy_println_bool(bool v) {
    printf("%s\n", v ? "true" : "false");
}

void vy_println_char(char c) {
    printf("%c\n", c);
}

void vy_print_raw(vy_string_t* s) {
    printf("%s", s ? s->data : "");
    fflush(stdout);
}

void vy_eprint_str(vy_string_t* s) {
    fprintf(stderr, "%s\n", s ? s->data : "");
}

vy_string_t* vy_io_read_line(void) {
    char buf[4096];
    if (!fgets(buf, sizeof(buf), stdin)) {
        return vy_str_from_cstr("");
    }
    size_t len = strlen(buf);
    if (len > 0 && buf[len - 1] == '\n') buf[len - 1] = '\0';
    return vy_str_from_cstr(buf);
}

void vy_assert(bool cond, vy_string_t* msg) {
    if (!cond) {
        fprintf(stderr, "ASSERTION FAILED: %s\n", msg ? msg->data : "assertion failed");
        exit(1);
    }
}

void vy_panic(vy_string_t* msg) {
    fprintf(stderr, "VEYRA PANIC: %s\n", msg ? msg->data : "panic");
    exit(1);
}

/* --- Filesystem --- */
vy_string_t* vy_fs_read_file(vy_string_t* path) {
    if (!path) return vy_str_from_cstr("");
    FILE* f = fopen(path->data, "rb");
    if (!f) return vy_str_from_cstr("");
    fseek(f, 0, SEEK_END);
    long sz = ftell(f);
    fseek(f, 0, SEEK_SET);
    if (sz < 0) {
        fclose(f);
        return vy_str_from_cstr("");
    }
    vy_string_t* out = vy_str_alloc_len((size_t)sz);
    size_t n = fread(out->data, 1, (size_t)sz, f);
    out->data[n] = '\0';
    out->len = (int64_t)n;
    fclose(f);
    return out;
}

bool vy_fs_write_file(vy_string_t* path, vy_string_t* content) {
    if (!path || !content) return false;
    FILE* f = fopen(path->data, "wb");
    if (!f) return false;
    size_t n = fwrite(content->data, 1, (size_t)content->len, f);
    fclose(f);
    return n == (size_t)content->len;
}

bool vy_fs_append_file(vy_string_t* path, vy_string_t* content) {
    if (!path || !content) return false;
    FILE* f = fopen(path->data, "ab");
    if (!f) return false;
    size_t n = fwrite(content->data, 1, (size_t)content->len, f);
    fclose(f);
    return n == (size_t)content->len;
}

bool vy_fs_exists(vy_string_t* path) {
    if (!path) return false;
    struct stat st;
    return stat(path->data, &st) == 0;
}

bool vy_fs_remove(vy_string_t* path) {
    if (!path) return false;
    return remove(path->data) == 0;
}

bool vy_fs_mkdir(vy_string_t* path) {
    if (!path) return false;
    return mkdir(path->data, 0755) == 0 || errno == EEXIST;
}

/* --- Environment & Process --- */
vy_string_t* vy_env_get(vy_string_t* name) {
    if (!name) return vy_str_from_cstr("");
    const char* val = getenv(name->data);
    return vy_str_from_cstr(val ? val : "");
}

bool vy_env_set(vy_string_t* name, vy_string_t* val) {
    if (!name || !val) return false;
    return setenv(name->data, val->data, 1) == 0;
}

void vy_process_exit(int64_t code) {
    vy_runtime_shutdown();
    exit((int)code);
}

int64_t vy_process_exec(vy_string_t* cmd) {
    if (!cmd) return -1;
    return (int64_t)system(cmd->data);
}

/* --- Time --- */
int64_t vy_time_now_ms(void) {
    struct timespec ts;
    clock_gettime(CLOCK_REALTIME, &ts);
    return (int64_t)ts.tv_sec * 1000LL + (int64_t)(ts.tv_nsec / 1000000LL);
}

void vy_time_sleep_ms(int64_t ms) {
    if (ms <= 0) return;
    struct timespec req;
    req.tv_sec = ms / 1000;
    req.tv_nsec = (ms % 1000) * 1000000LL;
    nanosleep(&req, NULL);
}

/* --- Math --- */
int64_t vy_math_abs_int(int64_t x) { return x < 0 ? -x : x; }
double vy_math_abs_float(double x) { return fabs(x); }
double vy_math_sqrt(double x) { return sqrt(x); }
double vy_math_pow(double base, double exp) { return pow(base, exp); }
double vy_math_floor(double x) { return floor(x); }
double vy_math_ceil(double x) { return ceil(x); }

/* --- JSON helpers --- */
vy_string_t* vy_json_escape(vy_string_t* s) {
    if (!s) return vy_str_from_cstr("");
    size_t cap = (size_t)s->len * 2;
    vy_string_t* out = vy_str_alloc_len(cap);
    size_t j = 0;
    for (int64_t i = 0; i < s->len; i++) {
        char c = s->data[i];
        switch (c) {
            case '"': out->data[j++] = '\\'; out->data[j++] = '"'; break;
            case '\\': out->data[j++] = '\\'; out->data[j++] = '\\'; break;
            case '\n': out->data[j++] = '\\'; out->data[j++] = 'n'; break;
            case '\r': out->data[j++] = '\\'; out->data[j++] = 'r'; break;
            case '\t': out->data[j++] = '\\'; out->data[j++] = 't'; break;
            default: out->data[j++] = c; break;
        }
    }
    out->data[j] = '\0';
    out->len = (int64_t)j;
    return out;
}

static const char* find_json_value(const char* json, const char* key) {
    char pattern[256];
    snprintf(pattern, sizeof(pattern), "\"%s\"", key);
    const char* p = strstr(json, pattern);
    if (!p) return NULL;
    p += strlen(pattern);
    while (*p && isspace((unsigned char)*p)) p++;
    if (*p != ':') return NULL;
    p++;
    while (*p && isspace((unsigned char)*p)) p++;
    return p;
}

vy_string_t* vy_json_get_string(vy_string_t* json, vy_string_t* key) {
    if (!json || !key) return vy_str_from_cstr("");
    const char* p = find_json_value(json->data, key->data);
    if (!p || *p != '"') return vy_str_from_cstr("");
    p++;
    const char* start = p;
    while (*p && *p != '"') {
        if (*p == '\\' && *(p + 1)) p++;
        p++;
    }
    int64_t len = (int64_t)(p - start);
    vy_string_t* out = vy_str_alloc_len((size_t)len);
    if (len > 0) memcpy(out->data, start, (size_t)len);
    return out;
}

int64_t vy_json_get_int(vy_string_t* json, vy_string_t* key) {
    if (!json || !key) return 0;
    const char* p = find_json_value(json->data, key->data);
    if (!p) return 0;
    return (int64_t)strtoll(p, NULL, 10);
}

bool vy_json_get_bool(vy_string_t* json, vy_string_t* key) {
    if (!json || !key) return false;
    const char* p = find_json_value(json->data, key->data);
    if (!p) return false;
    return strncmp(p, "true", 4) == 0;
}

/* --- Networking (POSIX TCP & HTTP/1.1) --- */
int64_t vy_tcp_listen(vy_string_t* host, int64_t port) {
    int fd = socket(AF_INET, SOCK_STREAM, 0);
    if (fd < 0) return -1;
    int opt = 1;
    setsockopt(fd, SOL_SOCKET, SO_REUSEADDR, &opt, sizeof(opt));

    struct sockaddr_in addr;
    memset(&addr, 0, sizeof(addr));
    addr.sin_family = AF_INET;
    addr.sin_port = htons((uint16_t)port);
    if (host && host->len > 0) {
        inet_pton(AF_INET, host->data, &addr.sin_addr);
    } else {
        addr.sin_addr.s_addr = INADDR_ANY;
    }

    if (bind(fd, (struct sockaddr*)&addr, sizeof(addr)) < 0) {
        close(fd);
        return -1;
    }
    if (listen(fd, 64) < 0) {
        close(fd);
        return -1;
    }
    return (int64_t)fd;
}

int64_t vy_tcp_accept(int64_t server_fd) {
    struct sockaddr_in client_addr;
    socklen_t len = sizeof(client_addr);
    int cfd = accept((int)server_fd, (struct sockaddr*)&client_addr, &len);
    return (int64_t)cfd;
}

int64_t vy_tcp_connect(vy_string_t* host, int64_t port) {
    if (!host) return -1;
    struct addrinfo hints, *res = NULL;
    memset(&hints, 0, sizeof(hints));
    hints.ai_family = AF_INET;
    hints.ai_socktype = SOCK_STREAM;
    char port_str[16];
    snprintf(port_str, sizeof(port_str), "%lld", (long long)port);
    if (getaddrinfo(host->data, port_str, &hints, &res) != 0 || !res) {
        return -1;
    }
    int fd = socket(res->ai_family, res->ai_socktype, res->ai_protocol);
    if (fd >= 0) {
        if (connect(fd, res->ai_addr, res->ai_addrlen) < 0) {
            close(fd);
            fd = -1;
        }
    }
    freeaddrinfo(res);
    return (int64_t)fd;
}

vy_string_t* vy_tcp_read(int64_t fd, int64_t max_bytes) {
    if (fd < 0 || max_bytes <= 0) return vy_str_from_cstr("");
    char* buf = (char*)vy_alloc((size_t)max_bytes + 1);
    ssize_t n = recv((int)fd, buf, (size_t)max_bytes, 0);
    if (n <= 0) return vy_str_from_cstr("");
    buf[n] = '\0';
    vy_string_t* out = (vy_string_t*)vy_alloc(sizeof(vy_string_t));
    out->len = (int64_t)n;
    out->data = buf;
    return out;
}

int64_t vy_tcp_write(int64_t fd, vy_string_t* data) {
    if (fd < 0 || !data) return -1;
    ssize_t n = send((int)fd, data->data, (size_t)data->len, 0);
    return (int64_t)n;
}

void vy_tcp_close(int64_t fd) {
    if (fd >= 0) close((int)fd);
}

vy_string_t* vy_http_parse_method(vy_string_t* req) {
    if (!req || req->len == 0) return vy_str_from_cstr("");
    const char* sp = strchr(req->data, ' ');
    if (!sp) return vy_str_from_cstr("");
    return vy_str_substr(req, 0, (int64_t)(sp - req->data));
}

vy_string_t* vy_http_parse_path(vy_string_t* req) {
    if (!req || req->len == 0) return vy_str_from_cstr("/");
    const char* sp1 = strchr(req->data, ' ');
    if (!sp1) return vy_str_from_cstr("/");
    sp1++;
    const char* sp2 = strchr(sp1, ' ');
    if (!sp2) return vy_str_from_cstr("/");
    return vy_str_substr(req, (int64_t)(sp1 - req->data), (int64_t)(sp2 - sp1));
}

vy_string_t* vy_http_parse_body(vy_string_t* req) {
    if (!req || req->len == 0) return vy_str_from_cstr("");
    const char* sep = strstr(req->data, "\r\n\r\n");
    if (!sep) return vy_str_from_cstr("");
    sep += 4;
    return vy_str_from_cstr(sep);
}

vy_string_t* vy_http_build_response(int64_t status, vy_string_t* content_type, vy_string_t* body) {
    const char* reason = "OK";
    if (status == 201) reason = "Created";
    else if (status == 400) reason = "Bad Request";
    else if (status == 404) reason = "Not Found";
    else if (status == 500) reason = "Internal Server Error";
    const char* ct = (content_type && content_type->len > 0) ? content_type->data : "text/plain; charset=utf-8";
    const char* b = body ? body->data : "";
    int64_t blen = body ? body->len : 0;
    size_t cap = (size_t)blen + 512;
    vy_string_t* out = vy_str_alloc_len(cap);
    int n = snprintf(out->data, cap + 1,
        "HTTP/1.1 %lld %s\r\n"
        "Content-Type: %s\r\n"
        "Content-Length: %lld\r\n"
        "Connection: close\r\n"
        "\r\n%s",
        (long long)status, reason, ct, (long long)blen, b);
    if (n < 0) n = 0;
    if ((size_t)n > cap) n = (int)cap;
    out->len = (int64_t)n;
    out->data[n] = '\0';
    return out;
}

vy_string_t* vy_http_get(vy_string_t* url) {
    if (!url || strncmp(url->data, "http://", 7) != 0) {
        return vy_str_from_cstr("");
    }
    const char* rest = url->data + 7;
    const char* slash = strchr(rest, '/');
    char hostport[256];
    const char* path = slash ? slash : "/";
    size_t hplen = slash ? (size_t)(slash - rest) : strlen(rest);
    if (hplen >= sizeof(hostport)) hplen = sizeof(hostport) - 1;
    memcpy(hostport, rest, hplen);
    hostport[hplen] = '\0';

    char host[256];
    int64_t port = 80;
    char* colon = strchr(hostport, ':');
    if (colon) {
        size_t hl = (size_t)(colon - hostport);
        memcpy(host, hostport, hl);
        host[hl] = '\0';
        port = strtoll(colon + 1, NULL, 10);
    } else {
        strcpy(host, hostport);
    }

    int64_t fd = vy_tcp_connect(vy_str_from_cstr(host), port);
    if (fd < 0) return vy_str_from_cstr("");

    char req[1024];
    snprintf(req, sizeof(req), "GET %s HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", path, host);
    vy_tcp_write(fd, vy_str_from_cstr(req));

    vy_string_t* resp = vy_str_from_cstr("");
    for (;;) {
        vy_string_t* chunk = vy_tcp_read(fd, 4096);
        if (chunk->len == 0) break;
        resp = vy_str_concat(resp, chunk);
    }
    vy_tcp_close(fd);
    return resp;
}
