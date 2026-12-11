# tigr-mmdb

MaxMind DB (`.mmdb`, GeoIP2 / GeoLite2 / DB-IP) reader for Tigr. Version 0.2 reads a database file with ranged
reads and a small page cache: an 8.3 MB country database is never loaded whole and never converted to hex text.
Record sizes 24, 28 and 32, IPv4 and IPv6 trees, every data type, damaged files are refused instead of crashing.

Use `from mmdb_reader import open_file`. The 0.1 API (`from mmdb import ...`, hex text byte ranges, 24-bit only)
still works unchanged, see [Legacy API](#legacy-api-mmdb).

## Install and example

```sh
daomai install tigr-mmdb
```

```python
from mmdb_reader import open_file

r = open_file("dbip-country-lite.mmdb")          # a MmReader; check ok before use
if not r.ok:
    print("cannot open: " + r.error)
else:
    res = r.lookup("8.8.8.8")                     # MmResult: found, prefix_len, offset, error
    if res.found:
        print(str(res.prefix_len))                # 17
        print(r.record_json(res.offset))          # {"continent":{...},"country":{"iso_code":"US",...}}
        rec = r.record(res.offset)                # MmVal tree, see below
        c = rec.find("country")
        iso = rec.items[c].items[rec.items[c].find("iso_code")].text
    r.close()
```

Build and run natively (`daomai build app.tg -o app`): `daomai run` cannot call the file functions.
Windows works as installed. **Linux needs one extra file** because DaoMai cannot select code by target:
next to your program create `mmdb_sys.tg` containing

```python
from mmdb_sys_linux import *
```

(`tests/select_linux/` is a working example; `--target=linux`).

## Design

- **Sans-IO core, thin file layer.** All logic (tree walk, decoder, JSON) reads bytes through `MmReader.u8(pos)`. A
  reader is built either over a file (`open_file`) or over a `list[int]` (`open_bytes`); there is no process-wide
  table and any number of databases can be open.
- **File layer.** `mmdb_sys.tg` (Windows, kernel32) and `mmdb_sys_linux.tg` (libc `pread`) expose the same six
  functions. Pages of 1 KiB are cached direct-mapped (default 1024 pages = 1 MiB of file; `open_file_cached(path, n)`
  picks another power of two). The metadata is found by scanning the last 128 KiB for the marker, like Go and Rust.
- **No floating point.** The Linux back end of DaoMai 0.2.4 rejects `float`, so doubles and floats are decoded from
  their bits and printed with Burger-Dybvig shortest digits over big integers (`mmdb_reader/_float.tg`). The output
  is byte-identical to Go's `encoding/json` (`1e+21`, `1.5e-7`, `100`, `0.1` for a binary32 `0.1`). uint64 and
  uint128 are exact decimal text (`MmVal.text`; `MmVal.i` holds them when they fit 63 bits).
- **Corrupt input is data, not a crash.** Reads outside the file, pointers outside the data section, pointer chains and
  loops (depth 512), maps or arrays larger than the data section, more than 500000 values per record, bad sizes,
  record sizes other than 24/28/32, a tree that does not fit the file are all reported through `error`/`ok` and empty
  results. `tests/test_robust.tg` truncates and byte-flips a database 520 times.
- **Semantics follow Go v2 and Rust.** IPv4 queries on an IPv6 tree start at the node reached by 96 zero bits; the
  prefix length is counted in the address family of the query, with `network_v6` set when an IPv4 query lands in a
  record above the IPv4 subtree (Go's `Prefix()` then returns `::/n`). An IPv6 query on an IPv4-only database is an
  error. `::ffff:a.b.c.d` takes the full IPv6 path (databases carry the alias subtree).
- Data cache container and end marker types (12, 13) are reported as unsupported data, as Go does. `networks()`
  iteration is not implemented.

## API (`mmdb_reader`)

| Name | Purpose |
| --- | --- |
| `open_file(path) -> MmReader` | file-backed reader, 1024 cached pages |
| `open_file_cached(path, slots)` | same with `slots` pages (a power of two, 1 to 65536); 4096 gives about 7 times the speed on a country database |
| `open_bytes(data: list[int])` | reader over memory (copies the list) |
| `r.ok`, `r.error` | open result; `r.close()` releases the file |
| `r.meta` (`MmMeta`) | `node_count`, `record_size`, `ip_version`, `database_type`, `languages`, `major`, `minor`, `build_epoch`, `description_keys`, `description_values` |
| `r.lookup(ip: str) -> MmResult` | text address (`1.2.3.4`, `2001:db8::1`, `::ffff:1.2.3.4`, zone ignored) |
| `r.lookup_addr(bytes: list[int])` | 4 or 16 big-endian address bytes |
| `MmResult` | `error` (`""` when fine), `found`, `offset` (in the data section, same number as Go's `Offset()`), `prefix_len`, `network_v6` |
| `r.record(offset) -> MmVal` | decoded value tree; kind `MM_NULL` and `r.error` set when the record is damaged |
| `r.record_json(offset)`, `r.lookup_json(ip)` | compact JSON identical to Go's `json.Marshal` of the decoded value (sorted keys, bytes as base64, shortest floats); `"null"` when absent |
| `r.lookup_value(ip)` | lookup and decode in one call |
| `MmVal` | `kind` (`MM_UTF8`, `MM_DOUBLE`, `MM_BYTES`, `MM_UINT16`, `MM_UINT32`, `MM_MAP`, `MM_INT32`, `MM_UINT64`, `MM_UINT128`, `MM_ARRAY`, `MM_BOOL`, `MM_FLOAT`, `MM_NULL`), `i`, `big`, `text`, `lo`, `b`, `blob`, `items`, `keys`, `find(key)` |
| `value_json(v)`, `parse_ip(text)`, `be_decimal(bytes)`, `double_json(hi, lo)`, `float32_json(bits)` | helpers |

`MmVal` fields by kind: strings in `text`; uint16, uint32, int32 in `i`; uint64 and uint128 in `text` (decimal) and in
`i` unless `big`; double: `i` is the high and `lo` the low 32 bits of the IEEE value, `text` its shortest decimal;
float: `i` is the 32 bits; bool in `b`; bytes in `blob`; arrays in `items`; maps in `keys` + `items` (database order,
repeated keys possible: `find` returns the last).

## Tests

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File tests\run_tests.ps1 [-Daomai PATH] [-RealDb FILE.mmdb] [-BytesUtil DIR] [-Rust] [-NoLinux]
```

- `tests/test_golden.tg`: every row of `tests/data/*.tsv` (found, prefix, offset, JSON of 3 to 385 addresses per
  database) must equal what Go's `oschwald/maxminddb-golang` v2 returned, for 10 generated databases (IPv4 and IPv6
  trees, 24/28/32-bit records, with and without the IPv4 alias subtree, a tree without IPv4 subtree, 400 random doubles
  and 400 random floats, strings needing 1, 2 and 3 size extension bytes, uint128, int32 extremes, bytes, unicode).
  Run for the file reader and for the in-memory reader.
- `tests/test_robust.tg`: hand made databases (pointer loop, huge map, deep nesting, bad metadata), 520 damaged copies,
  float formatting corner cases, address parser.
- `-RealDb`: 6000 random and edge addresses of the DB-IP country database against Go. Not committed (CC-BY-4.0).
- `-Rust`: `tests/golden/rust_check` runs the Rust `maxminddb` 0.33 crate over the same databases and compares found,
  prefix and JSON with Go's rows (one different last digit is accepted where a float lies exactly between two
  shortest candidates: Go and Rust break that tie differently, Tigr follows Go).
- `tests/golden/main.go` regenerates `tests/data` (needs Go; `mmdbwriter` is used only here to write the files).
- Legacy tests: `tests/test_mmdb.tg` (needs `tigr-bytesutil` on the path).

Result on 2026-12-12: Windows x64 native: golden 40 passed (42 with `-RealDb`), robust 40 passed; Linux x64 (Debian,
WSL2) native: the same counts; Go and Rust agree on all rows (`rust_check`: 219 to 385 rows per database, 2000 real).

## Performance

DB-IP country lite (8.3 MB, 24-bit, 1.38 M nodes), 50000 random IPv4 lookups, file reads through the cache.
Lookups per second, tree walk only / walk plus decoding the full record (10 languages, about 700 bytes of JSON):

| cache pages | Windows x64 | Linux x64 (WSL2, ext4) |
| --- | --- | --- |
| 256 (256 KiB) | 28 k / 10 k | 12 k / 6 k |
| 1024 (default) | 58 k / 13 k | 22 k / 10 k |
| 4096 (4 MiB) | 400 k / 18 k | 300 k / 21 k |

(`tests/bench.tg db=FILE n=50000 slots=1024`.) Reading the file through WSL's `/mnt` 9p mount is 20 times slower.

## Origin

Ported with the real libraries as references; the reader is written in Tigr, no code is copied.

- [oschwald/maxminddb-golang](https://github.com/oschwald/maxminddb-golang) v2.9.1, ISC License, Copyright (c) 2015
  Gregory J. Oschwald: lookup semantics (IPv4 start node, prefix lengths), decoder limits, the golden reference.
- [oschwald/maxminddb-rust](https://github.com/oschwald/maxminddb-rust) crate `maxminddb` 0.33.0, ISC License, same
  copyright: structure of the decoder, second reference.
- MaxMind DB file format specification (https://maxmind.github.io/MaxMind-DB/).
- Test tooling only: [maxmind/mmdbwriter](https://github.com/maxmind/mmdbwriter) v1.2.0 (Apache-2.0 or MIT) writes the
  test databases. The DB-IP Lite data used for the optional real-database test is CC-BY-4.0 (DB-IP.com), never
  committed. See `LICENSE-UPSTREAM`.

## Legacy API (`mmdb`)

Version 0.1 stays as it was: `from mmdb import table_add, mmdb_lookup_json_ipv4, mmdb_lookup_json_v6hex,
mmdb_metadata_json` (and the helpers listed in `MODULE_MAP.md`) with hex text byte ranges registered in a process-wide
table, 24-bit records, trusted input, depends on `tigr-bytesutil`. New code should use `mmdb_reader`.

## Licenses

- [LICENSE-MIT](LICENSE-MIT)
- [LICENSE-APACHE](LICENSE-APACHE)
- [LICENSE-UPSTREAM](LICENSE-UPSTREAM) (ISC texts of the referenced libraries)

## Module map

See [MODULE_MAP.md](MODULE_MAP.md) for source ownership, public API signatures and import/dependency edges.
