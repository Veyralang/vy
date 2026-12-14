#include <cstdint>
#include <cstdlib>
#include <iostream>

int main(int argc, char** argv) {
    int64_t n = argc > 1 ? std::strtoll(argv[1], nullptr, 10) : 100000000LL;
    int64_t sum = 0;
    for (int64_t i = 0; i < n; i++) {
        sum += i;
    }
    std::cout << sum << "\n";
    return 0;
}
