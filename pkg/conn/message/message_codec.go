package message

import (
	"ricebean/pkg/protos"
)

// 消息 编解码器
type MessageCodec interface {
	Encode(message *protos.Base_InternalMessage, isClientMsg bool) ([]byte, error) //编码
	Decode(data []byte) (*protos.Base_InternalMessage, error)                      //解码
}
