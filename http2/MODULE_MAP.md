# Module map

## Capabilities

Distribution `tigr-http2` exposes `import http2`.

| Capability | Public API | Verified targets |
| --- | --- | --- |
| Frame, HPACK and SETTINGS codecs | `http2` | windows-x64, linux-x64 |
| Client (no I/O and over a `Transport`) | `http2` | windows-x64, linux-x64 |
| Client over TCP | `http2.tcp` | windows-x64, linux-x64 |
| Client over TLS | `http2.secure` | windows-x64 |

## Source ownership

See [docs/architecture.md](docs/architecture.md).

## Dependencies

- `http2`: none.
- `http2.tcp`: `tigr_net`.
- `http2.secure`: `tigr_tls` (`tls`, `tls_net`), `tigr_net`.
