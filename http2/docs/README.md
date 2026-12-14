# http2 documentation

`http2` provides the byte-level building blocks of HTTP/2. It opens no sockets and keeps no connection state apart from the HPACK dynamic tables.

| Page | Contents |
|---|---|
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
| `HpackEncoder`, `HpackDecoder` | [HPACK](hpack.md) |
| `Settings`, `encode_settings`, `decode_settings` | [Settings](settings.md) |

## Requirements

No dependencies on other modules. `update.json` lists Windows x64 and Linux x64 as verified targets.
