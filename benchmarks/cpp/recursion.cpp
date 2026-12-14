#include <cstdint>
#include <cstdlib>
#include <iostream>

static int64_t fib(int64_t n) {
    if (n <= 1) return n;
    return fib(n - 1) + fib(n - 2);
}

int main(int argc, char** argv) {
    int64_t n = argc > 1 ? std::strtoll(argv[1], nullptr, 10) : 38;
    std::cout << fib(n) << "\n";
    return 0;
}
