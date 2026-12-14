#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

int main(int argc, char** argv) {
    int64_t n = argc > 1 ? strtoll(argv[1], NULL, 10) : 1000000;
    int64_t* arr = (int64_t*)malloc((size_t)n * sizeof(int64_t));
    for (int64_t i = 0; i < n; i++) {
        arr[i] = i % 97;
    }
    int64_t sum = 0;
    for (int r = 0; r < 10; r++) {
        for (int64_t i = 0; i < n; i++) {
            sum += arr[i];
        }
    }
    printf("%lld\n", (long long)sum);
    free(arr);
    return 0;
}
