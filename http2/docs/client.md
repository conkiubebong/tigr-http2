# HTTP/2 client

The client has three layers:

| Name | Import | Needs | Role |
|---|---|---|---|
| `H2Connection` | `http2` | nothing | protocol state, no I/O: feed it bytes, write the bytes it hands out |
| `H2Client`, `Transport` | `http2` | nothing | blocking requests over any byte stream |
| `h2_tcp_connect`, `TcpTransport` | `http2.tcp` | `tigr_net` | cleartext with prior knowledge (`h2c`) |
| `h2_tls_connect`, `TlsTransport` | `http2.secure` | `tigr_tls`, `tigr_net` | TLS with ALPN `h2` |

## A request over TLS

The TLS configuration brings the random seed and the clock, as `tls_net` requires. This example takes them from `tigr_win32`.

```tigr
from tls import ClientConfig
from win32.random import random_bytes
from win32.clock import unix_millis
from http2 import H2Client, H2Response, H2Config, chrome_config
from http2.secure import h2_tls_connect

def main() -> None:
    tls: ClientConfig = ClientConfig("www.google.com")
    tls.seed = random_bytes(48)
    tls.now_ms = unix_millis()
    wire: H2Config = chrome_config()
    client: H2Client = h2_tls_connect("www.google.com:443", tls, wire, 10000)
    if client.error() != "":
        print(client.error())
        return
    headers: list[list[str]] = [["user-agent", "example"], ["accept", "*/*"]]
    empty: list[u8] = []
    r: H2Response = client.request("GET", "https", "www.google.com", "/", headers, empty, 30000)
    if r.ok():
        print(r.status, len(r.body))
    else:
        print(r.error)
    client.close()

main()
```

An empty `ClientConfig.alpn` is filled with `h2` and `http/1.1`. When the server does not select `h2`, `client.error()` says so; this client does not fall back to HTTP/1.1.

## Requests and responses

```
H2Client(transport: Transport, config: H2Config)
request(method, scheme, authority, path, headers, body, timeout_ms = -1) -> H2Response
start(method, scheme, authority, path, headers, body, timeout_ms = -1) -> int
wait(stream_id, timeout_ms = -1) -> H2Response
ping(timeout_ms = -1) -> bool
usable() -> bool
error() -> str
close()
```

- `headers` is a list of `[name, value]` pairs, sent after the pseudo-headers in your order. Names are lower-cased. A `host` header replaces the authority and is not sent itself. Nothing else is added: supply `content-length`, `user-agent` and the like yourself.
- `body` is a `list[u8]`. An empty body ends the stream with the headers.
- `request`, `start` raise `ValueError` for an invalid request (CR, LF or NUL in a value, a connection-specific header, a character above U+00FF, `CONNECT`) or when the connection can take no more requests.
- `timeout_ms` bounds the whole call. On timeout the stream is cancelled, `error` is `http2: timed out` and the connection stays usable.
- Overlapping requests: call `start` several times, then `wait` for each, in any order. `start` waits when the server's concurrent stream limit is reached.

`H2Response` has `status`, `headers` (in the order received, repeated names kept), `trailers`, `informational` (1xx statuses), `body`, `complete`, `error`, `error_code` and `retryable`. `header(name)` returns the first value. `ok()` is true when the response arrived whole. A response can have a `status` and still an `error`, for instance when the stream was reset during the body.

`retryable` is set when the server says it did not process the request (GOAWAY or `REFUSED_STREAM`): send it again on a new connection.

The body is not decompressed. Cookies, redirects, proxies and connection pooling are left to the caller.

## Your own transport

Subclass `Transport`. Results follow `tigr_net.Conn`: `read` returns the number of bytes, 0 at end of stream or a negative error; `write` sends everything or returns a negative error; `timed_out(code)` tells a deadline apart from other errors.

## Without I/O

```tigr
from http2 import H2Connection, H2Config, H2Response

def main() -> None:
    cfg: H2Config = H2Config()
    conn: H2Connection = H2Connection(cfg)
    headers: list[list[str]] = []
    body: list[u8] = []
    sid: int = conn.send_request("GET", "https", "example.com", "/", headers, body)
    out: list[int] = conn.take_output()    # write these bytes to the server
    print(len(out) > 0)    # True
    # the server's SETTINGS, then HEADERS with :status 200 and END_STREAM
    reply: list[int] = [0, 0, 0, 4, 0, 0, 0, 0, 0, 0, 0, 1, 1, 5, 0, 0, 0, 1, 0x88]
    conn.feed(reply)
    r: H2Response = conn.take_response(sid)
    print(r.status)    # 200

main()
```

Write `take_output()` after `send_request` and after every `feed`. Call `eof()` when the transport ends. `is_open(sid)` is true until the stream is finished, `take_body(sid)` drains the body as it arrives, `cancel(sid)` resets a stream and `close()` sends GOAWAY. `feed` never raises for what the server sends: a connection error sets `error` and queues GOAWAY.

## Limits against a hostile server

Set them on `H2Config`.

| Field | Default | When exceeded |
|---|---|---|
| `max_header_list_size` (or setting 6) | 262144 | connection error |
| `max_header_block` | 262144 compressed bytes | connection error |
| `max_continuations` | 64 | connection error |
| `max_idle_frames` | 10000 control frames without progress | connection error |
| `max_body_size` | 64 MiB per response | stream cancelled |
| `max_informational` | 16 | stream error |

The receive windows, the frame size you announce, message framing (`:status`, header names and values, `content-length`) and frame lengths are enforced too. There is no timeout unless you pass one.

See [Browser fingerprints](fingerprints.md) for what goes on the wire.
