# Limitations and troubleshooting

## Not implemented

- The server side.
- HTTP/1.1 fallback and the `h2c` upgrade from HTTP/1.1.
- `CONNECT` tunnels, request trailers and sending a request body piece by piece.
- Server push: promised streams are refused.
- Redirects, cookies, decompression, proxies, connection pooling.
- The frame codec does not add or remove padding and priority fields, see [Frames](frames.md); `H2Connection` does.

## Known defects in HPACK decoding

| Input | What happens |
|---|---|
| A table size update after the first header field of a block | Accepted, although RFC 7541 allows updates only at the start. |
| Any block that raises `ValueError` | With DaoMai 0.2.7, some memory used by that call is not freed. A process that serves many hostile connections grows. |

Release v0.1.0 has no client. It also has a wrong Huffman table for bytes outside printable ASCII, so such header values decode to other characters, stops with an uncatchable trap on a truncated header block, decodes blocks over 65535 bytes wrongly, forgets a smaller dynamic table size and writes characters above U+00FF as values that are not bytes. These are fixed on the `main` branch and are not yet in a release.

## Troubleshooting

**A native build stops with `fatal: access violation`.** Seen with DaoMai 0.2.6 and 0.2.7 on Windows when `HpackDecoder.decode` reads a header field. The builds tested with DaoMai 0.2.11 did not crash.

**`--strict` build errors inside `tigr_net` or `tigr_tls`.** With DaoMai 0.2.11 those modules do not pass `--strict`. Build programs that import `http2.tcp` or `http2.secure` without it.

**`http2: the server preface is not SETTINGS`.** The server does not speak HTTP/2 on this port without TLS or without ALPN `h2`.
**`ValueError: http2: frame header truncated` or `frame payload truncated`.** The buffer does not yet hold a whole frame. Read more data and call `decode_frame` again.

**`ValueError: hpack: truncated header block`.** The block is incomplete. Check that you joined the HEADERS payload with every CONTINUATION payload.

**`ValueError: hpack: table size update above the limit`.** The peer uses a larger table than the size you gave `HpackDecoder`. Give it the `header_table_size` you announce in SETTINGS.

**`ValueError: hpack: index out of range`.** The decoder's table differs from the encoder's. Use one decoder per connection, decode every block, in order.

**Non-ASCII header values arrive garbled.** HPACK strings here are one byte per character, without UTF-8, see [HPACK](hpack.md).
