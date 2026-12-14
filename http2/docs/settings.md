# SETTINGS payloads

A SETTINGS payload is a sequence of 6-byte entries: a 2-byte identifier and a 4-byte value (RFC 7540 section 6.5).

```
Settings()
encode_settings(s: Settings) -> list[int]
decode_settings(data: list[int]) -> Settings
encode_setting_pairs(pairs: list[list[int]]) -> list[int]
```

`encode_setting_pairs` writes only the `[identifier, value]` pairs you give, in order. The [client](client.md) uses it.

| Field | Identifier | Default |
|---|---|---|
| `header_table_size` | 1 | 4096 |
| `enable_push` | 2 | 1 |
| `max_concurrent_streams` | 3 | 2147483647 (stands for no limit) |
| `initial_window_size` | 4 | 65535 |
| `max_frame_size` | 5 | 16384 |
| `max_header_list_size` | 6 | 2147483647 (stands for no limit) |

## Send and read settings

```tigr
from http2 import FRAME_SETTINGS, Frame, Settings, encode_frame, decode_frame, encode_settings, decode_settings

def main() -> None:
    settings: Settings = Settings()
    settings.enable_push = 0
    settings.max_frame_size = 32768

    wire: list[int] = encode_frame(Frame(FRAME_SETTINGS, 0, 0, encode_settings(settings)))
    print(len(wire))    # 45

    frame: Frame = decode_frame(wire, 0)
    received: Settings = decode_settings(frame.payload)
    print(received.enable_push)    # 0
    print(received.max_frame_size)    # 32768

    acknowledgement: list[int] = encode_frame(Frame(FRAME_SETTINGS, 1, 0, []))    # flag 0x1 is ACK
    print(len(acknowledgement))    # 9

main()
```

## Behaviour to know

- `encode_settings` always writes all six entries, 36 bytes, including fields you left at their defaults.
- `decode_settings` starts from the defaults and applies the entries it finds. The result does not tell which entries were present, so it cannot be used to apply a partial update on top of earlier settings. Do not decode the empty payload of an acknowledgement as new settings.
- Unknown identifiers are ignored.
- A payload length that is not a multiple of 6 raises `ValueError`. Values are not range checked.
