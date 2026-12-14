# HPACK header compression

HPACK (RFC 7541) turns a header list into a header block. A header list is a `list[list[str]]` of `[name, value]` pairs.

```
HpackEncoder(max_table_size: int = 4096)
HpackEncoder.encode(headers: list[list[str]]) -> list[int]
HpackDecoder(max_table_size: int = 4096)
HpackDecoder.decode(data: list[int]) -> list[list[str]]
HpackEncoder.set_policy(policy: HpackPolicy)
HpackEncoder.set_max_table_size(size: int)
HpackDecoder.set_max_list_size(size: int)
```

## One encoder and one decoder per connection

Both keep a dynamic table that changes with every block. Use one encoder for all the blocks you send on a connection and one decoder for all the blocks you receive, and process blocks in the order they travel.

```tigr
from http2 import HpackEncoder, HpackDecoder

def main() -> None:
    encoder: HpackEncoder = HpackEncoder()
    decoder: HpackDecoder = HpackDecoder()

    headers: list[list[str]] = [["x-request-id", "abc"]]
    first: list[int] = encoder.encode(headers)
    second: list[int] = encoder.encode(headers)
    print(len(first))    # 18
    print(len(second))    # 1, an index into the dynamic table

    one: list[list[str]] = decoder.decode(first)
    print(one[0][1])    # abc
    two: list[list[str]] = decoder.decode(second)
    print(two[0][1])    # abc

main()
```

## What the encoder emits

Without a policy:

- A header found in the static or dynamic table with the same name and value becomes an index.
- Every other header is a literal with incremental indexing, so it is added to the dynamic table, `authorization` and `cookie` included.
- Strings are not Huffman coded.

An `HpackPolicy` changes this:

| Field | Effect |
|---|---|
| `huffman` | `HUFFMAN_NEVER`, `HUFFMAN_SHORTER` (only when strictly shorter) or `HUFFMAN_ALWAYS` |
| `no_index` | names sent as literals without indexing |
| `never_index` | names sent as never-indexed literals |
| `cookie_never_below` | never index a `cookie` value shorter than this |
| `skip_large` | do not index an entry over 3/4 of the table |

`browser_hpack()` returns the choices of nghttp2, which the [client presets](fingerprints.md) use.

`set_max_table_size` changes the table size; the next block starts with the size update.
## What the decoder accepts

Indexed fields, all three literal forms, Huffman-coded strings and dynamic table size updates.

```tigr
from http2 import HpackDecoder

def main() -> None:
    # RFC 7541 appendix C.4.1, a request with a Huffman-coded :authority
    block: list[int] = [0x82, 0x86, 0x84, 0x41, 0x8c, 0xf1, 0xe3, 0xc2, 0xe5, 0xf2, 0x3a, 0x6b, 0xa0, 0xab, 0x90, 0xf4, 0xff]
    decoder: HpackDecoder = HpackDecoder()
    headers: list[list[str]] = decoder.decode(block)
    for header in headers:
        print(header[0] + " " + header[1])

main()
```

`decode` raises `ValueError` for an index that does not exist, a truncated block, an integer that is too large, a value outside 0 to 255 and a table size update above the configured size. After an error the table may be partly updated, so close the connection (HTTP/2 `COMPRESSION_ERROR`). `decode` also raises for invalid Huffman padding, the EOS symbol and, after `set_max_list_size`, a decoded list over the limit.

## Table size

Give `HpackDecoder` the `header_table_size` you announce in your [SETTINGS](settings.md), and `HpackEncoder` a size no larger than the one your peer announced. The decoder's size cannot be changed after construction. The decoder follows the size updates the peer sends, up to the configured size.

## Characters

Each character becomes one value equal to its code point. Only characters U+0000 to U+00FF can be encoded: `encode` raises `ValueError` for a higher code point and leaves the dynamic table unchanged. Convert other text to bytes yourself, one character per byte. The decoder likewise turns each byte into one character and does not decode UTF-8.
