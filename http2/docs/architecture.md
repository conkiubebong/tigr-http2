# Architecture

The sources are re-exported by [`__init__.tg`](../__init__.tg), except the two socket adapters.

| File | Contents |
|---|---|
| [`_frame.tg`](../_frame.tg) | frame constants, `Frame`, `encode_frame`, `decode_frame` |
| [`_hpack.tg`](../_hpack.tg) | static table, Huffman code table, integer and string coding, encoder and decoder |
| [`_settings.tg`](../_settings.tg) | `Settings` and its payload codec |
| [`_config.tg`](../_config.tg) | `H2Config` and the browser presets |
| [`_conn.tg`](../_conn.tg) | the client protocol state machine, without I/O |
| [`_client.tg`](../_client.tg) | `Transport` and the blocking `H2Client` |
| [`tcp.tg`](../tcp.tg) | adapter over `tigr_net` |
| [`secure.tg`](../secure.tg) | adapter over `tls_net` |

Names starting with `_` are internal and may change.

## Tests

The tests are in the repository, not in the installed package. Run them from the repository root:

```sh
daomai run --strict --path . tests/test_http2.tg
daomai run --path . tests/test_h2client.tg
```

They cover frame round trips, HPACK round trips and static table indexing, SETTINGS payloads, HPACK integer coding, malformed and truncated header blocks, large blocks, table size updates, characters above U+00FF and frame limits. `test_h2client.tg` drives the client with a scripted server: fingerprints, flow control, stream and connection errors and hostile input.

`tests/interop` holds a server on `golang.org/x/net/http2` and clients that run the same checks over TCP and TLS; the commands are at the top of the files.
