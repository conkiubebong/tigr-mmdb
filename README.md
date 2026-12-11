# tigr-mmdb

MaxMind GeoIP2 `.mmdb` file reader for Tigr. Looks up IPv4 and IPv6 addresses against a local database and returns the matching record as a JSON string. Supports record sizes 24/28/32, all MaxMind data types, and is safe on damaged files.

## Install

```
daomai install tigr-mmdb
```

## Quick start

```tigr
import mmdb

# Register the mmdb file bytes (hex-encoded) in the byte table.
# node_count and data_base come from the file metadata.
# mmdb.table_add(offset, length, hex_bytes)

# Look up an IPv4 address
json_str = mmdb.mmdb_lookup_json_ipv4("8.8.8.8", node_count, data_base)
print(json_str)  # {"continent":{"code":"NA",...},"country":{"iso_code":"US",...}}

# Look up an IPv6 address (32 hex chars = 16 bytes, big-endian)
json_str = mmdb.mmdb_lookup_json_v6hex("20010db80000000000000000000000001", node_count, data_base)

# Read the database metadata
meta_json = mmdb.mmdb_metadata_json(meta_start)
```

## API

### `table_add(off: int, length: int, hx: str) -> None`
Register a byte range from the mmdb file (hex-encoded) in the in-memory byte table. Must be called before any lookup; in production one call covers the entire file.

### `mmdb_lookup_json_ipv4(ip: str, node_count: int, data_base: int) -> str`
Look up a dotted-decimal IPv4 address (e.g. `"8.8.8.8"`). Returns the matching data record as a JSON string, or `"null"` when the address is not in the database.

### `mmdb_lookup_json_v6hex(addr_hex32: str, node_count: int, data_base: int) -> str`
Look up a 16-byte IPv6 address encoded as 32 lowercase hex characters. Returns the record as JSON or `"null"`.

### `mmdb_metadata_json(meta_start: int) -> str`
Decode the database metadata section starting at byte offset `meta_start`. Returns a JSON object with database type, description, IP version and build epoch.

### `read_hex(offset: int, length: int) -> str`
Read `length` bytes at `offset` from the registered byte table, returned as a lowercase hex string. Used internally by all decode functions.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ❌ |

## License
MIT or Apache-2.0 — see LICENSE files.
