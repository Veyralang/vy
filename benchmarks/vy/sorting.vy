import std.core
import std.string

fn quicksort(arr: [Int], lo: Int, hi: Int) {
    if lo >= hi {
        return
    }
    let pivot = arr[(lo + hi) / 2]
    var i = lo
    var j = hi
    while i <= j {
        while arr[i] < pivot {
            i = i + 1
        }
        while arr[j] > pivot {
            j = j - 1
        }
        if i <= j {
            let tmp = arr[i]
            arr[i] = arr[j]
            arr[j] = tmp
            i = i + 1
            j = j - 1
        }
    }
    if lo < j {
        quicksort(arr, lo, j)
    }
    if i < hi {
        quicksort(arr, i, hi)
    }
}

fn main() {
    var n: Int = 100000
    if args_count() > 1 {
        n = parse_int(args_get(1))
    }
    var arr: [Int] = []
    var seed: Int = 1234567
    for i in 0..n {
        seed = (seed * 1103515245 + 12345) % 2147483647
        arr.push(seed)
    }
    quicksort(arr, 0, n - 1)
    var checksum: Int = 0
    for i in 0..n {
        if i > 0 && arr[i - 1] > arr[i] {
            panic("not sorted")
        }
        checksum = checksum + (arr[i] % 1000)
    }
    println(checksum)
}
