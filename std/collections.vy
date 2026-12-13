/// Veyra Standard Library: Collection Utilities

/// Returns the sum of all integers in `items`.
pub fn sum_ints(items: [Int]) -> Int {
    var total = 0
    for x in items {
        total += x
    }
    return total
}

/// Returns true if `items` contains `target`.
pub fn contains_int(items: [Int], target: Int) -> Bool {
    for x in items {
        if x == target {
            return true
        }
    }
    return false
}
