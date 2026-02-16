package codec

import "ricebean/pkg/conn/packet"

/**
 * 创建4字节消息头 Uint8Array
 * @param type 包类型（0~255）
 * @param length 包体长度（0~16777215）最大包大小：1 << 24 = 2^24 = 16777216 字节（16MB）
 * @returns 4字节消息头（大端序）
 */
func HeaderEncode(typ packet.Type, len int32) []byte {
	typBytes := make([]byte, 1)
	typBytes[0] = byte(typ)
	lenBytes := IntToBytes(int(len))
	headerBytes := append(typBytes, lenBytes...)
	return headerBytes
}

/**
 * 解析4字节消息头 Uint8Array
 * @param header 4字节消息头
 * @returns { type: 包类型, length: 包长度 }
* header := buf.Next(HeadLength)
*/
func HeaderDecode(header []byte) (int, packet.Type, error) {
	if len(header) != HeadLength {
		return 0, 0x00, packet.ErrInvalidPomeloHeader
	}
	typ := header[0]
	/*
		if typ < packet.Handshake || typ > packet.Kick {
			return 0, 0x00, packet.ErrWrongPomeloPacketType
		}
	*/
	size := BytesToInt(header[1:])

	if size > MaxPacketSize {
		return 0, 0x00, ErrPacketSizeExcced
	}

	return size, packet.Type(typ), nil
}

// BytesToInt decode packet data length byte to int(Big end)
func BytesToInt(b []byte) int {
	result := 0
	for _, v := range b {
		result = result<<8 + int(v)
	}
	return result
}

// IntToBytes encode packet data length to bytes(Big end)
func IntToBytes(n int) []byte {
	buf := make([]byte, 3)
	buf[0] = byte((n >> 16) & 0xFF)
	buf[1] = byte((n >> 8) & 0xFF)
	buf[2] = byte(n & 0xFF)
	return buf
}
