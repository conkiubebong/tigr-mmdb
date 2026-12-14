# Records and metadata

## Ways to read a record

| Call | Returns |
|---|---|
| `r.lookup_json(ip)` | JSON text, `"null"` when there is no record or on error |
| `r.record_json(offset)` | JSON text of the record at a `result.offset`, `"null"` on error |
| `r.lookup_value(ip)` | the decoded `MmVal`, kind `MM_NULL` when there is no record or on error |
| `r.record(offset)` | the decoded `MmVal` at a `result.offset`, kind `MM_NULL` on error |

`lookup_json` and `lookup_value` do not tell a missing record from a bad address. Use [`lookup`](lookup.md) when that matters.

## JSON

`value_json(v)` writes compact JSON the way Go's `json.Marshal` writes the decoded value:

- map keys are sorted; a repeated key keeps its last value;
- `uint64` and `uint128` are plain numbers, even above 2^53;
- bytes are a base64 string;
- `double` and `float` use the shortest digits that read back to the same value.

A `double` or `float` that is not finite is written as `NaN`, `+Inf` or `-Inf`, which is not valid JSON.

## The value tree

`MmVal.kind` is one of `MM_NULL`, `MM_UTF8`, `MM_DOUBLE`, `MM_BYTES`, `MM_UINT16`, `MM_UINT32`, `MM_MAP`, `MM_INT32`, `MM_UINT64`, `MM_UINT128`, `MM_ARRAY`, `MM_BOOL`, `MM_FLOAT`.

| Field | Holds |
|---|---|
| `i` | `uint16`, `uint32`, `int32`, and `uint64`/`uint128` that fit 63 bits |
| `big` | `True` when a `uint64`/`uint128` does not fit `i`; read `text` |
| `text` | a string, or the decimal text of `uint64`, `uint128`, `double`, `float` |
| `lo` | low 32 bits of a `double` (`i` holds the high 32 bits) |
| `b` | a boolean |
| `blob` | bytes |
| `items` | array elements, or map values in the order of `keys` |
| `keys` | map keys in database order |

`v.find(key)` gives the index of a key in a map, or `-1`.

This program prints the ISO country code of an address. The `country` / `iso_code` layout belongs to GeoLite2 and DB-IP country databases, not to the file format.

```tigr
from mmdb_reader import open_file, MmReader, MmVal, MM_MAP

def main() -> None:
    r: MmReader = open_file("GeoLite2-Country.mmdb")
    if not r.ok:
        print(r.error)
        return
    v: MmVal = r.lookup_value("8.8.8.8")
    code: str = ""
    if v.kind == MM_MAP:
        c: int = v.find("country")
        if c >= 0:
            k: int = v.items[c].find("iso_code")
            if k >= 0:
                code = v.items[c].items[k].text
    print("country: " + code)
    r.close()

main()
```

## Metadata

`r.meta` is filled when the database opens.

```tigr
from mmdb_reader import open_file, MmReader

def main() -> None:
    r: MmReader = open_file("GeoLite2-Country.mmdb")
    if not r.ok:
        print(r.error)
        return
    print("type: " + r.meta.database_type)
    print("format: " + str(r.meta.major) + "." + str(r.meta.minor))
    print("tree: " + str(r.meta.node_count) + " nodes, " + str(r.meta.record_size) + " bits")
    print("IP version: " + str(r.meta.ip_version))
    print("build epoch: " + str(r.meta.build_epoch))
    for language in r.meta.languages:
        print("language: " + language)
    for k in range(len(r.meta.description_keys)):
        print(r.meta.description_keys[k] + ": " + r.meta.description_values[k])
    r.close()

main()
```

## Number helpers

These work on their own, without a database and without floating point:

```tigr
from mmdb_reader import double_json, float32_json, be_decimal

def main() -> None:
    print(double_json(0x40091eb8, 0x51eb851f))            # 3.14 (high and low 32 bits)
    print(float32_json(0x3dcccccd))                       # 0.1
    print(be_decimal([1, 0, 0, 0, 0, 0, 0, 0, 0]))        # 18446744073709551616

main()
```
