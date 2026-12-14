# 0.1 API (`mmdb`)

The `mmdb` import is the first version of the reader, kept for programs that use it. New programs should use [`mmdb_reader`](quick-start.md).

It does not open files. The program registers byte ranges of the database as hex text, and the functions read only from those ranges. It needs `tigr-bytesutil` and is tested on Windows x64.

## Functions

| Function | Meaning |
|---|---|
| `table_add(off, length, hx)` | register `length` bytes found at file offset `off`, as hex text |
| `read_hex(offset, length)` | the hex text of a range, `""` when no single registered range holds all of it |
| `mmdb_lookup_json_ipv4(ip, node_count, data_base)` | record of a dotted IPv4 address as JSON, or `"null"` |
| `mmdb_lookup_json_v6hex(addr_hex32, node_count, data_base)` | the same for an IPv6 address given as 32 hex characters |
| `mmdb_metadata_json(meta_start)` | the metadata map as JSON |

`node_count` comes from the metadata. `data_base` is the start of the data section, `node_count * 6 + 16`. `meta_start` is the offset just after the metadata marker (`\xab\xcd\xefMaxMind.com`).

## Example

A one-node IPv6 tree whose left record points at the text `hi`:

```tigr
from mmdb import table_add, mmdb_lookup_json_v6hex

def main() -> None:
    table_add(0, 6, "000011000001")    # node 0: left record 17, right record 1
    table_add(22, 3, "426869")         # data section: the string "hi"
    print(mmdb_lookup_json_v6hex("00000000000000000000000000000001", 1, 22))    # "hi"

main()
```

## Limits

- Record size 24 only.
- `mmdb_lookup_json_ipv4` works only with IPv6 trees. In an IPv4-only database it starts 96 bits down the tree and answers `"null"`.
- Bytes values are shown as `<bytes:N>`; `double`, `float` and `uint128` as placeholders such as `<type3>`.
- Only `"` and `\` are escaped in JSON strings.
- Input is not checked. A damaged database, or a range that was not registered, can stop the program.
- The registered ranges are global, so use one database per process.
