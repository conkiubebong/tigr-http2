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
| A truncated header block | The program stops with `trap: index out of range`. `except` does not catch it. |
| A header block of more than 65535 bytes | Positions are cut to 16 bits, so decoding goes wrong, for example with `ValueError: hpack: index out of range`. |
| A table size update below the configured size | Entries are evicted once, but later blocks use the configured size again, so references the peer may not make are still accepted. |
| A table size update above the configured size | Ignored without an error. |
| Invalid Huffman padding or codes | Not rejected; decoding of that string stops at the first bits that match no symbol. |

The decoder also has no limit on the decoded header list: `max_header_list_size` is not enforced.

## Troubleshooting

**`ValueError: http2: frame header truncated` or `frame payload truncated`.** The buffer does not yet hold a whole frame. Read more data and call `decode_frame` again.

**`ValueError: hpack: index out of range`.** The decoder's table differs from the encoder's. Use one decoder per connection, decode every block, in order.

**Non-ASCII header values arrive garbled.** HPACK strings here are one byte per character, without UTF-8, see [HPACK](hpack.md).
