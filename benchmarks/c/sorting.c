#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

static void quicksort(int64_t* arr, int64_t lo, int64_t hi) {
    if (lo >= hi) return;
    int64_t pivot = arr[(lo + hi) / 2];
    int64_t i = lo, j = hi;
    while (i <= j) {
        while (arr[i] < pivot) i++;
        while (arr[j] > pivot) j--;
        if (i <= j) {
            int64_t tmp = arr[i];
            arr[i] = arr[j];
            arr[j] = tmp;
            i++;
            j--;
        }
    }
    if (lo < j) quicksort(arr, lo, j);
    if (i < hi) quicksort(arr, i, hi);
}

int main(int argc, char** argv) {
    int64_t n = argc > 1 ? strtoll(argv[1], NULL, 10) : 100000;
    int64_t* arr = (int64_t*)malloc((size_t)n * sizeof(int64_t));
    int64_t seed = 1234567;
    for (int64_t i = 0; i < n; i++) {
        seed = (seed * 1103515245 + 12345) % 2147483647;
        arr[i] = seed;
    }
    quicksort(arr, 0, n - 1);
    int64_t checksum = 0;
    for (int64_t i = 0; i < n; i++) {
        checksum += (arr[i] % 1000);
    }
    printf("%lld\n", (long long)checksum);
    free(arr);
    return 0;
}
