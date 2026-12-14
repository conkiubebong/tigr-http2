# tigr-http2

HTTP/2 frame codec, HPACK header compression and SETTINGS payload codec for Tigr. It is sans-IO: it turns values into lists of bytes and back, and your program does the networking. Streams, flow control and connection state are not implemented.

## Install

```sh
daomai install tigr-http2
```

## Quick start

```tigr
from http2 import HpackEncoder, HpackDecoder

def main() -> None:
    encoder: HpackEncoder = HpackEncoder()
    decoder: HpackDecoder = HpackDecoder()
    headers: list[list[str]] = [[":method", "GET"], [":path", "/"]]
    block: list[int] = encoder.encode(headers)
    print(len(block))    # 2
    decoded: list[list[str]] = decoder.decode(block)
    for header in decoded:
        print(header[0] + ": " + header[1])

main()
```

Bytes are a `list[int]` with values 0 to 255.

Before decoding header blocks from an untrusted peer, read [Limitations](http2/docs/limitations.md). Release v0.1.0 stops the program on a truncated block.

## Imports

| Import | Gives | Pages |
|---|---|---|
| `http2` | frames, HPACK, SETTINGS | [Frames](http2/docs/frames.md), [HPACK](http2/docs/hpack.md), [Settings](http2/docs/settings.md) |

Full index: [http2/docs/README.md](http2/docs/README.md). Licence: [MIT](http2/LICENSE-MIT) or [Apache-2.0](http2/LICENSE-APACHE).
