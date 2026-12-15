# tigr_http2

An HTTP/2 client for Tigr, with the frame codec, HPACK header compression and SETTINGS codec under it.

- Streams, flow control, PING, GOAWAY, RST_STREAM, with limits against hostile servers.
- Over any byte stream; adapters for `tigr_net` (cleartext) and `tigr_tls` (ALPN `h2`).
- Control of SETTINGS, window, priority, pseudo-header order, header order and HPACK, with presets for the [Chrome, Firefox and Safari HTTP/2 fingerprints](http2/docs/fingerprints.md).

The client is on the `main` branch and is not yet in a release.

## Install

```sh
daomai install tigr_http2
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

For requests, see [Client](http2/docs/client.md). Before using release v0.1.0 on input from an untrusted peer, read [Limitations](http2/docs/limitations.md).

## Imports

| Import | Gives | Pages |
|---|---|---|
| `http2` | client, frames, HPACK, SETTINGS | [Client](http2/docs/client.md), [Frames](http2/docs/frames.md), [HPACK](http2/docs/hpack.md), [Settings](http2/docs/settings.md) |
| `http2.tcp` | client over `tigr_net` | [Client](http2/docs/client.md) |
| `http2.secure` | client over `tigr_tls` | [Client](http2/docs/client.md) |

Full index: [http2/docs/README.md](http2/docs/README.md). Licence: [MIT](http2/LICENSE-MIT) or [Apache-2.0](http2/LICENSE-APACHE).
