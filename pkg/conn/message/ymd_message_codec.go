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

package message

import (
	"ricebean/pkg/protos"
)

// MessagesEncoder implements MessageEncoder interface
type YmdMessageCodec struct {
	DataCompression bool
}

// NewMessagesEncoder returns a new message encoder
func NewYmdMessageCodec() MessageCodec {
	t := &YmdMessageCodec{}

	return t
}

/*
	编码

Type:消息类型

	Request  Type = 0x00 //客户端请求
	Notify   Type = 0x01 //通知子节点
	Response Type = 0x02 //回复客户端
	Push     Type = 0x03 //推送客户端

MsgId :int32 消息Id
Route:string 路由地址
Data:bytes 消息内容
*/
func (t *YmdMessageCodec) Encode(msg *protos.Base_InternalMessage, isClientMsg bool) ([]byte, error) {
	buf := NewByteBuffer(nil)
	//----消息类型----
	routesCodesMutex.RLock()
	route, _ := codes[msg.MsgId]
	routesCodesMutex.RUnlock()
	msg.Route = route

	//----唯一 ID，通知模式下为零----
	buf.WriteInt32(msg.MsgId)
	//----路由地址----
	//buf.WriteString(msg.Route)
	//----消息内容----
	buf.WriteBytes(msg.Data)
	/*
		routesCodesMutex.RLock()
		code, compressed := routes[message.Route]
		routesCodesMutex.RUnlock()
	*/

	return buf.ToBytes(), nil
}

// 解码 Decode decodes the message 客户端解析数据
func (t *YmdMessageCodec) Decode(data []byte) (*protos.Base_InternalMessage, error) {
	if len(data) < msgHeadLength {
		return nil, ErrInvalidMessage
	}

	buf := NewByteBuffer(data)
	msg := &protos.Base_InternalMessage{}

	//----msgId，通知模式下为零----
	msgId, err := buf.ReadInt32()
	if err != nil {
		return nil, err
	}
	msg.MsgId = msgId
	//code := binary.BigEndian.Uint16(data[offset:(offset + 2)])
	routesCodesMutex.RLock()
	route, ok := codes[msg.MsgId]
	routesCodesMutex.RUnlock()
	if !ok {
		return nil, ErrRouteInfoNotFound
	}
	msg.Route = route
	/*
		//----字符串路由地址----
		m.Route, err = buf.ReadString()
		if err != nil {
			return nil, err
		}
		m.Route = strings.ReplaceAll(m.Route, "_", ".")
	*/
	//----消息内容数据----
	msg.Data = buf.ToBytes()
	return msg, nil
}
