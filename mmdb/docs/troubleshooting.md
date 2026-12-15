# Troubleshooting

## Messages from the reader

| Message | Cause |
|---|---|
| `cannot open <path>` | the file is missing or not readable; a relative path starts at the working directory |
| `not a MaxMind DB file (too short)` | the file is smaller than the metadata marker |
| `not a MaxMind DB file (metadata marker not found)` | not an `.mmdb` file, a truncated one, or still compressed (`.gz`, `.tar.gz`) |
| `invalid metadata: ...` | the metadata cannot be decoded or a required field is wrong |
| `unsupported record size N` | the record size is not 24, 28 or 32 |
| `unsupported binary format major version N` | only version 2 is read |
| `the search tree does not fit the file` | truncated or damaged file |
| `invalid IP address` | see the rules in [Lookups](lookup.md) |
| `an IPv6 address cannot be looked up in an IPv4-only database` | use an IPv4 address or an IPv6 database |
| `the database is not open` | `open_file` failed, or `close()` was called |
| `pointer outside the data section`, `data structure too deep`, `decode budget exceeded` and similar | the record is damaged |

## Build problems

**`module mmdb_reader not found`.** Run `daomai install tigr_mmdb` in the project. From a clone of the repository, pass `--path <repository root>`.

**The program fails on Linux around `kernel32.dll`.** The Linux file layer is not selected. See [Platforms](platforms.md).

**A Windows build fails around `libc.so.6`.** A local `mmdb_sys.tg` made for Linux is still next to the program.
