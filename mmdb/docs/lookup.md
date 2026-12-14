# Lookups

Everything on this page is imported from `mmdb_reader`.

## Opening a database

| Function | What it does |
|---|---|
| `open_file(path)` | Ranged reads through a cache of 1024 pages of 1 KiB. The whole file is not loaded. |
| `open_file_cached(path, slots)` | The same with `slots` pages. `slots` is rounded up to a power of two, from 1 to 65536. |
| `open_bytes(data)` | Reads from a `list[int]` of byte values held in memory. The list is copied. |

All three return an `MmReader`. Check `ok`; when it is `False`, `error` says why. Call `close()` to release a file. A closed reader has `ok == False`.

Opening reads the end of the file (up to 128 KiB) to find the metadata. The binary format major version must be 2 and the record size 24, 28 or 32.

## Looking up

`lookup(ip)` takes the text form of an address. `lookup_addr(addr)` takes 4 or 16 byte values in network order.

`parse_ip(text)` returns those bytes, or an empty list for a malformed address. It accepts no leading zeros in IPv4 parts, at most one `::`, an IPv4 tail such as `::ffff:1.2.3.4`, and ignores a `%zone` suffix.

`MmResult` fields:

| Field | Meaning |
|---|---|
| `error` | `""`, or why the lookup could not be done |
| `found` | a record is attached to the address |
| `offset` | position of the record in the data section, `-1` when not found |
| `prefix_len` | size of the network that the answer covers, in the address family of the query |
| `network_v6` | `True` when an IPv4 query hit an IPv6 tree that has no IPv4 subtree; `prefix_len` then counts IPv6 bits |

In an IPv6 database, an IPv4 address is looked up below 96 zero bits (`::a.b.c.d`). An IPv6 address in an IPv4-only database is an error.

## A complete example without a database file

This program builds a one-node IPv4 database in memory. Addresses below `128.0.0.0` map to the text `hi`; the others have no record.

```tigr
from mmdb_reader import open_bytes, MmReader, MmResult

def text(s: str, out: list[int]) -> None:
    out.append(64 + len(s))
    for ch in s:
        out.append(ord(ch))

def number(kind: int, value: int, out: list[int]) -> None:
    out.append(kind * 32 + 1)
    out.append(value)

def tiny_db() -> list[int]:
    out: list[int] = [0, 0, 17, 0, 0, 1]        # one node: left record 17, right record 1
    for _ in range(16):                          # separator
        out.append(0)
    text("hi", out)                              # data section
    for b in [171, 205, 239, 77, 97, 120, 77, 105, 110, 100, 46, 99, 111, 109]:
        out.append(b)                            # metadata marker
    out.append(224 + 4)                          # metadata: a map with 4 entries
    text("node_count", out)
    number(6, 1, out)
    text("record_size", out)
    number(5, 24, out)
    text("ip_version", out)
    number(5, 4, out)
    text("binary_format_major_version", out)
    number(5, 2, out)
    return out

def main() -> None:
    r: MmReader = open_bytes(tiny_db())
    if not r.ok:
        print(r.error)
        return
    for ip in ["1.2.3.4", "200.0.0.1", "1.2.3"]:
        res: MmResult = r.lookup(ip)
        if res.error != "":
            print(res.error)
        elif res.found:
            print(ip + " -> " + r.record_json(res.offset))
        else:
            print(ip + " -> no record")

main()
```

## Errors and damaged files

A damaged file does not stop the program: the reader reports an error and returns an empty result. It bounds pointer chains and nesting (depth 512) and the number of values decoded for one record (500000).

Where to read the error:

- after opening: `reader.error`;
- after `lookup` or `lookup_addr`: `result.error`;
- after `record` or `record_json`: `reader.error`.

## Cache

`open_file` reads a page only when a lookup needs it. `reader.reads` counts the page reads after opening, which helps when choosing `slots`. A benchmark is in `tests/benchmarks/bench.tg` of the repository.

Next: [Records and metadata](records.md).
