# tigr-mmdb

MaxMind DB (`.mmdb`) reader for Tigr, for GeoIP-style lookups. It reads the file in ranged pieces through a small page cache, handles record sizes 24, 28 and 32, IPv4 and IPv6 trees and all data types, and reports damaged files as errors. Tested on Windows x64 and Linux x64.

## Install

```
daomai install tigr-mmdb
```

Linux programs need one extra file, see [Platforms](mmdb/docs/platforms.md).

## Quick start

Put a database such as `GeoLite2-Country.mmdb` next to the program (no database ships with the module).

```tigr
from mmdb_reader import open_file, MmReader

def main() -> None:
    r: MmReader = open_file("GeoLite2-Country.mmdb")
    if not r.ok:
        print(r.error)
        return
    print(r.lookup_json("8.8.8.8"))    # "null" when the address has no record
    r.close()

main()
```

## Imports

| Import | Gives | Page |
|---|---|---|
| `mmdb_reader` | the reader: open, look up, decode, JSON | [Quick start](mmdb/docs/quick-start.md), [Lookups](mmdb/docs/lookup.md), [Records](mmdb/docs/records.md) |
| `mmdb_sys`, `mmdb_sys_linux` | the file layer for Windows and Linux | [Platforms](mmdb/docs/platforms.md) |
| `mmdb` | the older 0.1 API over hex byte ranges (needs `tigr-bytesutil`) | [0.1 API](mmdb/docs/legacy.md) |

Full index: [mmdb/docs/README.md](mmdb/docs/README.md). Licence: MIT or Apache-2.0; see also [LICENSE-UPSTREAM](mmdb/LICENSE-UPSTREAM).
