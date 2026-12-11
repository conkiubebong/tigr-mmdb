# Module map

Generated from the current .tg source tree for **tigr-mmdb**.

- Distribution/import identifiers: `mmdb`, `mmdb_reader`, `mmdb_sys`

## Capabilities

Install with `daomai install tigr-mmdb`. Imports: `mmdb_reader` (0.2 reader), `mmdb_sys` (file layer, Windows), `mmdb` (0.1 legacy API). Dependencies: `tigr-bytesutil` (legacy `mmdb` only). Verified targets: Windows x64 and Linux x64 (native builds). See the [install commands and example](README.md#install-and-example).

| Task | Public API | Source owner |
| --- | --- | --- |
| Open a database file (ranged reads, page cache) or a byte list | `open_file`, `open_file_cached`, `open_bytes`, `MmReader` | `mmdb_reader/_reader.tg` |
| Look up an address, get offset and prefix length | `MmReader.lookup`, `MmReader.lookup_addr`, `MmResult`, `parse_ip` | `mmdb_reader/_reader.tg` |
| Decode a record to a value tree or JSON | `MmReader.record`, `MmReader.record_json`, `MmReader.lookup_json`, `MmVal`, `value_json` | `mmdb_reader/_reader.tg` |
| Metadata | `MmReader.meta` (`MmMeta`) | `mmdb_reader/_reader.tg` |
| Shortest float text without floating point | `double_json`, `float32_json` | `mmdb_reader/_float.tg` |
| Platform file layer: `sys_open_read`, `sys_size`, `sys_read_at`, `sys_close`, `sys_ticks_ms` | Windows `mmdb_sys.tg`, Linux `mmdb_sys_linux.tg` (copy as `mmdb_sys.tg` next to the program) | `mmdb_sys.tg`, `mmdb_sys_linux.tg` |
| Legacy 0.1: hex byte ranges, 24-bit trees, one database per process | `table_add`, `read_hex`, `mmdb_lookup_json_ipv4`, `mmdb_lookup_json_v6hex`, `mmdb_metadata_json` | `mmdb.tg` |
## Source ownership

- `mmdb_reader/__init__.tg` (re-exports), `mmdb_reader/_reader.tg`, `mmdb_reader/_float.tg`
- `mmdb_sys.tg`, `mmdb_sys_linux.tg` (file layer, one per platform)
- `mmdb.tg` (legacy)

## Public API

`mmdb_reader` (0.2): classes `MmReader` (`lookup`, `lookup_addr`, `record`, `record_json`, `lookup_json`, `lookup_value`, `close`, `u8`, `node`), `MmResult`, `MmVal` (`find`), `MmMeta`; functions `open_file(path)`, `open_file_cached(path, slots)`, `open_bytes(data)`, `parse_ip(text)`, `parse_decimal(s)`, `be_decimal(be)`, `value_json(v)`, `double_json(hi, lo)`, `float32_json(bits)`, `shortest_digits(f, e, p, min_e, kout)`; constants `MM_*`. `mmdb_sys`: `sys_open_read`, `sys_create`, `sys_size`, `sys_read_at`, `sys_write`, `sys_close`, `sys_ticks_ms`.

Legacy `mmdb.tg` (0.1, unchanged):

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

- `mmdb.tg` → `hexcodec` (tigr-bytesutil)
- `mmdb_reader/_reader.tg` → `mmdb_sys`, `mmdb_reader/_float.tg`; no other module
