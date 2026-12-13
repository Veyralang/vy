# Module `fs.vy`

## `fn read_file(path: String) -> String`

Reads the entire contents of a file as a String.

## `fn write_file(path: String, content: String) -> Bool`

Writes `content` to `path`, creating or truncating the file.

## `fn append_file(path: String, content: String) -> Bool`

Appends `content` to `path`.

## `fn file_exists(path: String) -> Bool`

Returns true if `path` exists on disk.

## `fn remove_file(path: String) -> Bool`

Removes the file at `path`.

## `fn make_dir(path: String) -> Bool`

Creates a directory at `path`.

