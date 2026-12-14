# Platforms

| Platform | Status |
|---|---|
| Windows x64 | tested (native build) |
| Linux x64 | `mmdb_reader` tested (native build, run in WSL); needs the file below |
| Others, including Android | not tested; there is no file layer for them |

## Linux

The default file layer, `mmdb_sys`, calls `kernel32.dll`. The compiler cannot pick code by target, so a Linux program selects the Linux layer itself. Put a file named `mmdb_sys.tg` next to the program with this one line:

```
from mmdb_sys_linux import *
```

A local file wins over an installed module. Then build for Linux:

```
daomai build app.tg --target=linux -o app
```

Remove or move that file before you build the same folder for Windows.

The Linux layer is also needed for `open_bytes`, because the reader imports `mmdb_sys` in every case.

## File layer

Both layers give the same functions. Handles are plain integers and `-1` means failure. Data is a `list[int]` of byte values.

| Function | Does |
|---|---|
| `sys_open_read(path)` | open for reading |
| `sys_create(path)` | create or truncate for writing |
| `sys_size(handle)` | file length, `-1` on error |
| `sys_read_at(handle, offset, count)` | up to `count` bytes from `offset` |
| `sys_write(handle, data)` | append all of `data`; returns `bool` |
| `sys_close(handle)` | close |
| `sys_ticks_ms()` | monotonic milliseconds, for benchmarks |

```tigr
from mmdb_sys import sys_open_read, sys_size, sys_read_at, sys_close

def main() -> None:
    h: int = sys_open_read("GeoLite2-Country.mmdb")
    if h == -1:
        print("cannot open")
        return
    size: int = sys_size(h)
    head: list[int] = sys_read_at(h, 0, 16)
    print("size " + str(size) + ", read " + str(len(head)) + " bytes")
    sys_close(h)

main()
```
