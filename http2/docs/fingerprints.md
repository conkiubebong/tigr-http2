# Browser fingerprints

`H2Config` decides what a server can use to tell clients apart.

| Field | Controls |
|---|---|
| `settings` | SETTINGS entries as `[identifier, value]`, in order; any identifier |
| `window_increment` | the connection WINDOW_UPDATE after SETTINGS, 0 for none |
| `priority_frames` | PRIORITY frames after that, `[stream, depends on, weight 1..256, exclusive]` |
| `headers_priority` | priority fields in HEADERS, `[depends on, weight, exclusive]`, `[]` for none |
| `first_stream_id` | stream of the first request |
| `pseudo_order` | `m` `:method`, `a` `:authority`, `s` `:scheme`, `p` `:path` |
| `hpack` | an `HpackPolicy`, see [HPACK](hpack.md) |
| `split_cookies` | one `cookie` field per pair |

Header order is the order of the list you pass to `request`.

## Presets

| Preset | Akamai string | Priority in HEADERS |
|---|---|---|
| `chrome_config()` | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | exclusive on 0, weight 256 |
| `firefox_config()` | `1:65536;2:0;4:131072;5:16384\|12517377\|0\|m,p,a,s` | on 0, weight 42 |
| `safari_config()` | `2:0;3:100;4:2097152;9:1\|10420225\|0\|m,s,a,p` | none |

The presets follow the `chrome`, `firefox` and `safari` targets of curl-impersonate, not a capture of the browsers themselves. With the same header lists, SETTINGS, WINDOW_UPDATE, HEADERS (byte for byte, including HPACK, over two requests) and DATA matched what `libcurl-impersonate` sent to a local server; only the debug data of GOAWAY differed. `https://tls.peet.ws/api/all` reported the Akamai strings above for this client.

The presets cover HTTP/2 only. The TLS fingerprint comes from the TLS library, and `tigr_tls` does not imitate a browser. No header, such as `user-agent`, is added for you.

## Changing a preset

```tigr
from http2 import H2Config, firefox_config

def main() -> None:
    # PRIORITY frames and a later first stream, as older Firefox releases sent
    cfg: H2Config = firefox_config()
    cfg.priority_frames = [[3, 0, 201, 0], [5, 0, 101, 0], [7, 0, 1, 0]]
    cfg.first_stream_id = 15
    cfg.split_cookies = True
    print(len(cfg.priority_frames))    # 3

main()
```
