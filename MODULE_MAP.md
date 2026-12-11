# Module map

Generated from the current .tg source tree for **tigr-mmdb**.

- Distribution/import identifiers: `mmdb`

## Capabilities

Install with `daomai install tigr-mmdb`. Imports: `mmdb`. Dependencies: `tigr-bytesutil`. Verified targets: Windows x64 and Linux x64. See the [install commands and example](README.md#install-and-import).

| Task | Public API | Source owner |
| --- | --- | --- |
| Register and read database byte ranges | `table_add`, `read_hex` | `mmdb.tg` |
| Look up IPv4 or IPv6 records and decode metadata as JSON | `mmdb_lookup_json_ipv4`, `mmdb_lookup_json_v6hex`, `mmdb_metadata_json` | `mmdb.tg` |

Uses trusted caller-supplied byte ranges, 24-bit nodes and one database per process. IPv4 lookups expect an IPv6 tree with the IPv4 subtree after 96 zero bits.

## Source ownership

- `mmdb.tg`

## Public API

- `mmdb.tg` — `decimal_str(n: int)`
- `mmdb.tg` — `decode_array_body(start_pos: int, count: int, data_base: int)`
- `mmdb.tg` — `decode_map_body(start_pos: int, count: int, data_base: int)`
- `mmdb.tg` — `decode_pointer_target(offset_after_header: int, size: int, data_base: int)`
- `mmdb.tg` — `decode_uint_bytes(offset: int, size: int)`
- `mmdb.tg` — `decode_value_json(offset: int, data_base: int)`
- `mmdb.tg` — `find_char(s: str, ch: str, start: int)`
- `mmdb.tg` — `ipv4_start_node(node_count: int)`
- `mmdb.tg` — `json_escape(s: str)`
- `mmdb.tg` — `lookup_ipv4_data_offset(ip: str, node_count: int)`
- `mmdb.tg` — `lookup_v6_data_offset(addr_hex32: str, node_count: int)`
- `mmdb.tg` — `mmdb_hex_byte_at(hex_str: str, byte_pos: int)`
- `mmdb.tg` — `mmdb_hex_digit_value(ch: str)`
- `mmdb.tg` — `mmdb_hex_to_str(hex_str: str)`
- `mmdb.tg` — `mmdb_lookup_json_ipv4(ip: str, node_count: int, data_base: int)`
- `mmdb.tg` — `mmdb_lookup_json_v6hex(addr_hex32: str, node_count: int, data_base: int)`
- `mmdb.tg` — `mmdb_make_tag(next_pos: int, payload: str)`
- `mmdb.tg` — `mmdb_metadata_json(meta_start: int)`
- `mmdb.tg` — `parse_decimal_int(s: str)`
- `mmdb.tg` — `parse_ipv4_to_hex(ip: str)`
- `mmdb.tg` — `payload_size(payload: str)`
- `mmdb.tg` — `payload_type(payload: str)`
- `mmdb.tg` — `read_hex(offset: int, length: int)`
- `mmdb.tg` — `read_node24(node_index: int, child_index: int)`
- `mmdb.tg` — `read_size_and_type(offset: int)`
- `mmdb.tg` — `str_contains(hay: str, needle: str)`
- `mmdb.tg` — `table_add(off: int, length: int, hx: str)`
- `mmdb.tg` — `tag_next_pos(tagged: str)`
- `mmdb.tg` — `tag_payload(tagged: str)`
- `mmdb.tg` — `walk_v6(addr_hex32: str, node_count: int, start_node: int, start_depth: int)`

## Dependencies

- `mmdb.tg` → `hexcodec`
