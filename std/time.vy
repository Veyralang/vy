/// Veyra Standard Library: Time & Durations

extern "C" fn vy_time_now_ms() -> Int
extern "C" fn vy_time_sleep_ms(ms: Int)

/// Returns current Unix epoch time in milliseconds.
pub fn now_ms() -> Int {
    return vy_time_now_ms()
}

/// Sleeps the current thread for `ms` milliseconds.
pub fn sleep_ms(ms: Int) {
    vy_time_sleep_ms(ms)
}
