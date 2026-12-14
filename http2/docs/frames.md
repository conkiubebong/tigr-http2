# Frames

A frame is a 9-byte header (24-bit payload length, type, flags, 31-bit stream identifier) followed by the payload (RFC 7540 section 4.1).

```
Frame(type: int, flags: int, stream_id: int, payload: list[int])
encode_frame(frame: Frame) -> list[int]
decode_frame(data: list[int], offset: int) -> Frame
```

## Encode and decode

```tigr
from http2 import FRAME_DATA, FLAG_END_STREAM, Frame, encode_frame, decode_frame

def main() -> None:
    wire: list[int] = encode_frame(Frame(FRAME_DATA, FLAG_END_STREAM, 1, [104, 105]))
    print(len(wire))    # 11

    frame: Frame = decode_frame(wire, 0)
    print(frame.type)    # 0
    print(frame.flags)    # 1
    print(frame.stream_id)    # 1
    print(len(frame.payload))    # 2

main()
```

## Reading several frames from a buffer

A decoded frame occupies `9 + len(frame.payload)` bytes. `decode_frame` raises `ValueError` when the header or payload is incomplete, or the offset is negative. With a network buffer you can also test for a whole frame first, using the length in the first three bytes, and keep the unparsed bytes until more data arrives.

```tigr
from http2 import FRAME_PING, Frame, encode_frame, decode_frame

def complete_size(buffer: list[int], offset: int) -> int:
    # size of the frame at offset, or 0 if it has not fully arrived
    if len(buffer) - offset < 9:
        return 0
    size: int = 9 + buffer[offset] * 65536 + buffer[offset + 1] * 256 + buffer[offset + 2]
    if len(buffer) - offset < size:
        return 0
    return size

def show(buffer: list[int], offset: int) -> None:
    frame: Frame = decode_frame(buffer, offset)
    print(frame.payload[0])

def main() -> None:
    first: list[int] = [1, 2, 3, 4, 5, 6, 7, 8]
    second: list[int] = [8, 7, 6, 5, 4, 3, 2, 1]
    ping: Frame = Frame(FRAME_PING, 0, 0, first)
    pong: Frame = Frame(FRAME_PING, 0, 0, second)
    buffer: list[int] = encode_frame(ping)
    tail: list[int] = encode_frame(pong)
    for byte in tail:
        buffer.append(byte)
    buffer.append(0)    # start of a third frame

    offset: int = 0
    size: int = complete_size(buffer, offset)
    while size > 0:
        show(buffer, offset)    # 1, then 8
        offset = offset + size
        size = complete_size(buffer, offset)
    print(len(buffer) - offset)    # 1 byte left over

main()
```

## Types and flags

| Constant | Value |
|---|---|
| `FRAME_DATA` | 0 |
| `FRAME_HEADERS` | 1 |
| `FRAME_PRIORITY` | 2 |
| `FRAME_RST_STREAM` | 3 |
| `FRAME_SETTINGS` | 4 |
| `FRAME_PUSH_PROMISE` | 5 |
| `FRAME_PING` | 6 |
| `FRAME_GOAWAY` | 7 |
| `FRAME_WINDOW_UPDATE` | 8 |
| `FRAME_CONTINUATION` | 9 |
| `FLAG_END_STREAM` | 0x1 |
| `FLAG_END_HEADERS` | 0x4 |
| `FLAG_PADDED` | 0x8 |
| `FLAG_PRIORITY` | 0x20 |

There is no constant for the ACK flag of SETTINGS and PING. Its value is `0x1`.

## What the codec does not check

- The payload is returned as it is on the wire. Padding, the pad length byte and priority fields are not removed or added, whatever the flags say.
- Payload layouts of RST_STREAM, PING, GOAWAY, WINDOW_UPDATE and the other types are not interpreted.
- Frame size is not checked against `max_frame_size`. `encode_frame` raises `ValueError` for a payload longer than 16777215 bytes, which does not fit the length field.
- `encode_frame` keeps the low 8 bits of `type` and `flags` and the low 31 bits of `stream_id`. Payload values are copied unchanged, so keep them within 0 to 255.
