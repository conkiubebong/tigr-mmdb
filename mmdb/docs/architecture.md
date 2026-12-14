# Architecture and tests

## Parts

```mermaid
flowchart LR
    A[mmdb_reader/_reader.tg] --> S[mmdb_sys.tg]
    A --> F[mmdb_reader/_float.tg]
    S -. replaced on Linux by .-> L[mmdb_sys_linux.tg]
    O[mmdb/__init__.tg, the 0.1 API] --> H[hexcodec from tigr-bytesutil]
```

`mmdb_reader/__init__.tg` re-exports the reader. The 0.1 API shares no code with it. Paths are relative to the repository root; see the [module map](../MODULE_MAP.md).

The reader follows the behaviour of `oschwald/maxminddb-golang` v2 and the Rust `maxminddb` crate without copying their code; see [LICENSE-UPSTREAM](../LICENSE-UPSTREAM).

## Tests

From a clone of the repository, with `tigr-bytesutil` cloned next to it:

```
powershell -NoProfile -ExecutionPolicy Bypass -File tests\run_tests.ps1 -Daomai <path to daomai.exe>
```

| Part | Checks |
|---|---|
| `test_golden.tg` | lookups and records of generated databases against rows written by `maxminddb-golang` v2 |
| `test_robust.tg` | hand-made and damaged databases, number and address helpers |
| `test_mmdb.tg` | the 0.1 API on byte ranges from a real database |

The first two also run as Linux builds in WSL. The script's `test_mmdb.tg` step prints only its last lines and does not fail on `FAIL`, so read its output when you change the 0.1 API.

Options:

- `-RealDb <file.mmdb>`: compare 6000 addresses of your own database with Go (needs Go).
- `-Rust`: check the Go rows with the Rust crate (needs cargo).
- `-NoLinux`: skip the WSL builds.

`tests/synthetic_probe.tg` is a small check of the 0.1 API, and `tests/benchmarks/bench.tg` measures lookup speed (arguments `db=<file>`, `n=<lookups>`, `slots=<pages>`). The script runs neither.
