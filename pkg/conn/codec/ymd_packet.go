// Copyright (c) nano Author and TFG Co. All Rights Reserved.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package codec

import (
	"ricebean/pkg/conn/message"
	"ricebean/pkg/conn/packet"
)

/*
	消息包

规则:
1:长度(int32)，内容;
2:;
*/
type YmdPacket struct{}

func NewYmdPacket() *YmdPacket {
	return &YmdPacket{}
}

// 包编码
func (t *YmdPacket) Encode(typ packet.Type, data []byte) ([]byte, error) {
	/*
		if typ < packet.Handshake || typ > packet.Kick {
			return nil, packet.ErrWrongPomeloPacketType
		}
	*/
	if len(data) > MaxPacketSize {
		return nil, ErrPacketSizeExcced
	}

	p := &packet.Packet{Type: typ, Length: len(data)}
	headerBytes := HeaderEncode(p.Type, int32(p.Length))

	buf := message.NewByteBuffer(nil)
	//buf.WriteInt32(int32(p.Length)) //长度
	//buf.WriteByte(byte(p.Type))     //包类型 1:握手;2:握手确认;3:心跳;4:数据;5:踢掉;
	buf.WriteBytes(headerBytes) //包头
	buf.WriteBytes(data)        //内容
	buffer := buf.ToBytes()
	return buffer, nil
}

// 包解码 Decode decode the network bytes slice to packet.Packet(s)
func (t *YmdPacket) Decode(data []byte) ([]*packet.Packet, error) {
	buf := message.NewByteBuffer(data)

	//长度内容
	var (
		packets []*packet.Packet
		//err     error
	)

	for {
		if buf.Len() < HeadLength {
			break
		}
		header_bytes := buf.Next(HeadLength)
		size, typ, err := HeaderDecode(header_bytes)
		if err != nil {
			return nil, err
		}
		if buf.Len() < size {
			break
		}
		p := &packet.Packet{Type: typ, Length: size, Data: buf.Next(size)}
		packets = append(packets, p)
	}

	return packets, nil
}

/*
// 包编码
func (t *YmdPacket) Encode(typ packet.Type, data []byte) ([]byte, error) {
	if typ < packet.Handshake || typ > packet.Kick {
		return nil, packet.ErrWrongPomeloPacketType
	}

	if len(data) > MaxPacketSize {
		return nil, ErrPacketSizeExcced
	}

	p := &packet.Packet{Type: typ, Length: len(data)}
	headerBytes := HeaderEncode(p.Type, int32(p.Length))

	buf := message.NewByteBuffer(nil)
	//buf.WriteInt32(int32(p.Length)) //长度
	//buf.WriteByte(byte(p.Type))     //包类型 1:握手;2:握手确认;3:心跳;4:数据;5:踢掉;
	buf.WriteBytes(headerBytes) //包头
	buf.WriteBytes(data)        //内容
	buffer := buf.ToBytes()
	return buffer, nil
}

*/
