# Quick start

## Install

```
daomai install tigr-mmdb
```

The dependency `tigr-bytesutil` is installed with it. Only the [0.1 API](legacy.md) uses it.

## Look up an address

You need a `.mmdb` file, for example a GeoLite2 or DB-IP Lite database. The module ships none.

```tigr
from mmdb_reader import open_file, MmReader, MmResult

def main() -> None:
    r: MmReader = open_file("GeoLite2-Country.mmdb")
    if not r.ok:
        print("open failed: " + r.error)
        return
    res: MmResult = r.lookup("8.8.8.8")
    if res.error != "":
        print("lookup failed: " + res.error)
    elif not res.found:
        print("no record")
    else:
        print("network prefix: /" + str(res.prefix_len))
        print(r.record_json(res.offset))
    r.close()

main()
```

On Linux, first add the file layer described in [Platforms](platforms.md).

Next: [Lookups](lookup.md) and [Records and metadata](records.md).
