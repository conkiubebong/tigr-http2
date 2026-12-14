# http2 documentation

`http2` provides an HTTP/2 client and the byte-level building blocks under it: frames, HPACK and SETTINGS.

| Page | Contents |
|---|---|
| [Client](client.md) | requests, transports, limits |
| [Browser fingerprints](fingerprints.md) | what goes on the wire, presets |
| [Frames](frames.md) | building and parsing frames, types and flags |
| [HPACK](hpack.md) | compressing and decompressing header lists |
| [Settings](settings.md) | SETTINGS payloads |
| [Limitations](limitations.md) | what is missing, known defects, troubleshooting |
| [Architecture](architecture.md) | source files and how to run the tests |

## Public names

All are imported from `http2`.

| Name | Page |
|---|---|
| `Frame`, `encode_frame`, `decode_frame` | [Frames](frames.md) |
| `FRAME_DATA`, `FRAME_HEADERS`, `FRAME_PRIORITY`, `FRAME_RST_STREAM`, `FRAME_SETTINGS`, `FRAME_PUSH_PROMISE`, `FRAME_PING`, `FRAME_GOAWAY`, `FRAME_WINDOW_UPDATE`, `FRAME_CONTINUATION` | [Frames](frames.md) |
| `FLAG_END_STREAM`, `FLAG_END_HEADERS`, `FLAG_PADDED`, `FLAG_PRIORITY` | [Frames](frames.md) |
| `HpackEncoder`, `HpackDecoder`, `HpackPolicy`, `HUFFMAN_NEVER`, `HUFFMAN_SHORTER`, `HUFFMAN_ALWAYS` | [HPACK](hpack.md) |
| `Settings`, `encode_settings`, `decode_settings`, `encode_setting_pairs` | [Settings](settings.md) |
| `H2Connection`, `H2Client`, `Transport`, `H2Response` | [Client](client.md) |
| `h2_error_name`, `H2_NO_ERROR`, `H2_PROTOCOL_ERROR`, `H2_INTERNAL_ERROR`, `H2_FLOW_CONTROL_ERROR`, `H2_SETTINGS_TIMEOUT`, `H2_STREAM_CLOSED`, `H2_FRAME_SIZE_ERROR`, `H2_REFUSED_STREAM`, `H2_CANCEL`, `H2_COMPRESSION_ERROR`, `H2_CONNECT_ERROR`, `H2_ENHANCE_YOUR_CALM`, `H2_INADEQUATE_SECURITY`, `H2_HTTP_1_1_REQUIRED` | [Client](client.md) |
| `H2Config`, `chrome_config`, `firefox_config`, `safari_config`, `browser_hpack`, `SETTINGS_HEADER_TABLE_SIZE`, `SETTINGS_ENABLE_PUSH`, `SETTINGS_MAX_CONCURRENT_STREAMS`, `SETTINGS_INITIAL_WINDOW_SIZE`, `SETTINGS_MAX_FRAME_SIZE`, `SETTINGS_MAX_HEADER_LIST_SIZE` | [Fingerprints](fingerprints.md) |

`http2.tcp` and `http2.secure` are separate imports, see [Client](client.md).

## Requirements

Importing `http2` needs no other module. `http2.tcp` needs `tigr_net`; `http2.secure` needs `tigr_tls` and its dependencies. On Linux, `tigr_net` needs its `tigr_net_sys.tg` selection file.
