# Architecture

Three independent source files, re-exported by [`__init__.tg`](../__init__.tg).

| File | Contents |
|---|---|
| [`_frame.tg`](../_frame.tg) | frame constants, `Frame`, `encode_frame`, `decode_frame` |
| [`_hpack.tg`](../_hpack.tg) | static table, Huffman code table, integer and string coding, encoder and decoder |
| [`_settings.tg`](../_settings.tg) | `Settings` and its payload codec |

Names starting with `_` are internal and may change.

## Tests

The tests are in the repository, not in the installed package. Run them from the repository root:

```sh
daomai run --strict --path . tests/test_http2.tg
```

They cover frame round trips, HPACK round trips and static table indexing, SETTINGS payloads, HPACK integer coding, malformed and truncated header blocks, large blocks, table size updates, characters above U+00FF and frame limits.
