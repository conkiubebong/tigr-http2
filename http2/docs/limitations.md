# Limitations and troubleshooting

## Not implemented

- Stream states and multiplexing.
- Flow control windows.
- Connection management: the client preface, SETTINGS acknowledgement, PING replies, GOAWAY handling.
- Joining HEADERS and CONTINUATION payloads into one header block. Join them yourself before calling `HpackDecoder.decode`.
- Padding and priority fields, see [Frames](frames.md).
- Networking and TLS.

## Known defects in HPACK decoding

These matter when the input comes from a peer you do not trust.

| Input | What happens |
|---|---|
| Invalid Huffman padding or codes | Not rejected; decoding of that string stops at the first bits that match no symbol. |
| A table size update after the first header field of a block | Accepted, although RFC 7541 allows updates only at the start. |
| A small block that refers to a large table entry many times | Decoded in full. The decoder has no limit on the decoded header list: `max_header_list_size` is not enforced. |
| Any block that raises `ValueError` | With DaoMai 0.2.7, some memory used by that call is not freed. A process that serves many hostile connections grows. |

Release v0.1.0 also stops with an uncatchable trap on a truncated header block, decodes blocks over 65535 bytes wrongly, forgets a smaller dynamic table size and writes characters above U+00FF as values that are not bytes. These are fixed on the `main` branch and are not yet in a release.
## Troubleshooting

**A native build stops with `fatal: access violation`.** With DaoMai 0.2.6 and 0.2.7 on Windows, some programs built with `daomai build` crash when `HpackDecoder.decode` reads a header field; the quick start in the README is one of them. The same programs work with `daomai run`. v0.1.0 does this too, and it is not fixed here. Test your own native build before relying on it.

**`ValueError: http2: frame header truncated` or `frame payload truncated`.** The buffer does not yet hold a whole frame. Read more data and call `decode_frame` again.

**`ValueError: hpack: truncated header block`.** The block is incomplete. Check that you joined the HEADERS payload with every CONTINUATION payload.

**`ValueError: hpack: table size update above the limit`.** The peer uses a larger table than the size you gave `HpackDecoder`. Give it the `header_table_size` you announce in SETTINGS.

**`ValueError: hpack: index out of range`.** The decoder's table differs from the encoder's. Use one decoder per connection, decode every block, in order.

**Non-ASCII header values arrive garbled.** HPACK strings here are one byte per character, without UTF-8, see [HPACK](hpack.md).
