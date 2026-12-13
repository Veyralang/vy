/// Veyra Standard Library: Filesystem Operations

extern "C" fn vy_fs_read_file(path: String) -> String
extern "C" fn vy_fs_write_file(path: String, content: String) -> Bool
extern "C" fn vy_fs_append_file(path: String, content: String) -> Bool
extern "C" fn vy_fs_exists(path: String) -> Bool
extern "C" fn vy_fs_remove(path: String) -> Bool
extern "C" fn vy_fs_mkdir(path: String) -> Bool

/// Reads the entire contents of a file as a String.
pub fn read_file(path: String) -> String {
    return vy_fs_read_file(path)
}

/// Writes `content` to `path`, creating or truncating the file.
pub fn write_file(path: String, content: String) -> Bool {
    return vy_fs_write_file(path, content)
}

/// Appends `content` to `path`.
pub fn append_file(path: String, content: String) -> Bool {
    return vy_fs_append_file(path, content)
}

/// Returns true if `path` exists on disk.
pub fn file_exists(path: String) -> Bool {
    return vy_fs_exists(path)
}

/// Removes the file at `path`.
pub fn remove_file(path: String) -> Bool {
    return vy_fs_remove(path)
}

/// Creates a directory at `path`.
pub fn make_dir(path: String) -> Bool {
    return vy_fs_mkdir(path)
}
