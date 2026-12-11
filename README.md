# tigr-mmdb

Read 24-bit MaxMind DB search trees and decode selected records to JSON from caller-supplied byte ranges.

## Capabilities

Install with `daomai install tigr-mmdb`. Imports: `mmdb`. Dependencies: `tigr-bytesutil`. Verified targets: Windows x64 and Linux x64. See the [install commands and example](#install-and-import).

| Task | Public API | Source owner |
| --- | --- | --- |
| Register and read database byte ranges | `table_add`, `read_hex` | `mmdb.tg` |
| Look up IPv4 or IPv6 records and decode metadata as JSON | `mmdb_lookup_json_ipv4`, `mmdb_lookup_json_v6hex`, `mmdb_metadata_json` | `mmdb.tg` |

Uses trusted caller-supplied byte ranges, 24-bit nodes and one database per process. IPv4 lookups expect an IPv6 tree with the IPv4 subtree after 96 zero bits.

## Install and import

```sh
daomai install tigr-bytesutil-0.1.5
daomai install tigr-mmdb
```

The `tigr-mmdb` distribution exposes `mmdb.tg` as `mmdb`. Supply trusted, complete byte ranges encoded as hex, along with the node count and the data section's starting offset. The library uses a process-wide range table, does not open files, and does not expose a reset operation. Use one database per process. The IPv4 traversal assumes an IPv6 tree with the IPv4-compatible subtree reached by walking 96 zero bits.

Save as `app.tg` and run `daomai run app.tg`.

```tigr
from mmdb import table_add, mmdb_metadata_json

# A synthetic metadata record containing an empty map at offset 0.
table_add(0, 1, "e0")
assert mmdb_metadata_json(0) == "{}"
```

## Licenses

- [LICENSE-MIT](LICENSE-MIT)
- [LICENSE-APACHE](LICENSE-APACHE)
## API reference

Use `from mmdb import <name>` for the following API. Offsets and lengths refer to raw bytes, not hex characters. The decoder assumes structurally valid input and is not a validator for arbitrary MMDB files.

| Area | API and behavior |
| --- | --- |
| Install byte ranges | `table_add(off, length, hx)` adds a range. `read_hex(offset, length)` returns hex only if a single registered range covers the whole request. |
| Record lookups | `mmdb_lookup_json_ipv4`, `mmdb_lookup_json_v6hex` return a JSON record or `"null"` when the lookup finds no record. IPv6 input uses 32 hex digits. `mmdb_metadata_json` decodes the record at a supplied metadata offset. |
| Tree traversal | `read_node24`, `walk_v6`, `ipv4_start_node`, `parse_ipv4_to_hex`, `lookup_ipv4_data_offset`, `lookup_v6_data_offset` load child pointers, find subtrees or resolve a data section offset. |
| Record decoding | `read_size_and_type`, `decode_pointer_target`, `decode_uint_bytes`, `decode_value_json`, `decode_map_body`, `decode_array_body` read control fields, pointer targets and supported scalar or composite records. |
| Tagged values | `mmdb_make_tag`, `tag_next_pos`, `tag_payload` compose or split the internal `position\|payload` representation. `payload_type` and `payload_size` read the tagged header fields. |
| Encoding helpers | `mmdb_hex_digit_value`, `mmdb_hex_byte_at`, `mmdb_hex_to_str`, `json_escape` decode hex or escape a string for JSON. |
| Text helpers | `str_contains`, `find_char`, `parse_decimal_int`, `decimal_str` search text or convert decimal fields. |

### `mmdb.tg`

- `mmdb_hex_digit_value(ch: str) -> int` — Convert a hexadecimal digit to its integer value.
- `mmdb_hex_byte_at(hex_str: str, byte_pos: int) -> int` — Read a byte at a raw-byte offset in a hex string.
- `mmdb_hex_to_str(hex_str: str) -> str` — Decode hex bytes to UTF-8 text.
- `json_escape(s: str) -> str` — Escape text for use inside a JSON string.
- `str_contains(hay: str, needle: str) -> bool` — Test whether text contains a substring.
- `parse_decimal_int(s: str) -> int` — Parse a decimal integer.
- `decimal_str(n: int) -> str` — Format an integer as decimal text.
- `find_char(s: str, ch: str, start: int) -> int` — Find the first matching character at or after the supplied offset.
- `tag_next_pos(tagged: str) -> int` — Extract the next input offset from a tagged decoder result.
- `tag_payload(tagged: str) -> str` — Extract the payload from a tagged decoder result.
- `mmdb_make_tag(next_pos: int, payload: str) -> str` — Combine a next offset and payload into a tagged result.
- `payload_type(payload: str) -> int` — Extract the record type from a decoded header payload.
- `payload_size(payload: str) -> int` — Extract the record size from a decoded header payload.
- `table_add(off: int, length: int, hx: str)` — Register an offset, byte length and hex payload in the range table.
- `read_hex(offset: int, length: int) -> str` — Read a complete range from one registered entry.
- `read_node24(node_index: int, child_index: int) -> int` — Read a 24-bit child pointer from a search-tree node.
- `walk_v6(addr_hex32: str, node_count: int, start_node: int, start_depth: int) -> int` — Walk a 128-bit address from the supplied node and bit depth, returning a relative data offset or -1.
- `ipv4_start_node(node_count: int) -> int` — Find the IPv4 subtree by following up to 96 zero bits.
- `parse_ipv4_to_hex(ip: str) -> str` — Convert dotted-decimal IPv4 text to eight hex digits.
- `lookup_ipv4_data_offset(ip: str, node_count: int) -> int` — Find the relative data offset for an IPv4 address, or return -1.
- `lookup_v6_data_offset(addr_hex32: str, node_count: int) -> int` — Find the relative data offset for a 32-digit IPv6 hex address, or return -1.
- `read_size_and_type(offset: int) -> str` — Read a record’s control fields and return the next offset with its type and size.
- `decode_pointer_target(offset_after_header: int, size: int, data_base: int) -> str` — Resolve a pointer relative to the data section and return its target and next input offset.
- `decode_uint_bytes(offset: int, size: int) -> int` — Read an unsigned integer from big-endian bytes.
- `decode_value_json(offset: int, data_base: int) -> str` — Decode one value to a tagged JSON fragment.
- `decode_map_body(start_pos: int, count: int, data_base: int) -> str` — Decode the requested number of map entries to a tagged JSON object.
- `decode_array_body(start_pos: int, count: int, data_base: int) -> str` — Decode the requested number of array items to a tagged JSON array.
- `mmdb_lookup_json_ipv4(ip: str, node_count: int, data_base: int) -> str` — Return the decoded JSON record for an IPv4 address or the string "null".
- `mmdb_lookup_json_v6hex(addr_hex32: str, node_count: int, data_base: int) -> str` — Return the decoded JSON record for an IPv6 address in hex or the string "null".
- `mmdb_metadata_json(meta_start: int) -> str` — Decode the metadata record at the supplied absolute byte offset.


## Module map

See [MODULE_MAP.md](MODULE_MAP.md) for source ownership, public API signatures and import/dependency edges.

