#include <cstdint>
#include <cstdlib>
#include <iostream>
#include <vector>

int main(int argc, char** argv) {
    int64_t n = argc > 1 ? std::strtoll(argv[1], nullptr, 10) : 1000000;
    std::vector<int64_t> arr(n);
    for (int64_t i = 0; i < n; i++) {
        arr[i] = i % 97;
    }
    int64_t sum = 0;
    for (int r = 0; r < 10; r++) {
        for (int64_t x : arr) {
            sum += x;
        }
    }
    std::cout << sum << "\n";
    return 0;
}
