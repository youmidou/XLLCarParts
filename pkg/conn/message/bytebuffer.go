package message

import (
	"bytes"
	"encoding/binary"
	"errors"
)

type ByteBuffer struct {
	buf    *bytes.Buffer
	endian binary.ByteOrder
}

// 创建新的 ByteBuffer，默认 BigEndian，允许 data 为 nil
func NewByteBuffer(data []byte) *ByteBuffer {
	if data == nil {
		data = make([]byte, 0)
	}
	return &ByteBuffer{buf: bytes.NewBuffer(data), endian: binary.BigEndian}
}

// 设置字节序
func (b *ByteBuffer) SetEndian(order binary.ByteOrder) {
	b.endian = order
}

// 直接替换底层数据内容
func (b *ByteBuffer) SetData(data []byte) {
	b.buf.Reset()
	b.buf.Write(data)
}

// 获取最终的全部字节内容
func (b *ByteBuffer) ToBytes() []byte {
	return b.buf.Bytes()
}

// -------------------------------------------------------------
// 写入单个字节
func (b *ByteBuffer) WriteByte(v byte) error {
	return b.buf.WriteByte(v)
}

// 读取单个字节
func (b *ByteBuffer) ReadByte() (byte, error) {
	return b.buf.ReadByte()
}

// 写 int32
func (b *ByteBuffer) WriteInt32(v int32) error {
	return binary.Write(b.buf, b.endian, v)
}

// 读 int32
func (b *ByteBuffer) ReadInt32() (int32, error) {
	var v int32
	err := binary.Read(b.buf, b.endian, &v)
	return v, err
}

// 写 uint32
func (b *ByteBuffer) WriteUint32(v uint32) error {
	return binary.Write(b.buf, b.endian, v)
}

// 读 uint32
func (b *ByteBuffer) ReadUint32() (uint32, error) {
	var v uint32
	err := binary.Read(b.buf, b.endian, &v)
	return v, err
}

// 写 int64
func (b *ByteBuffer) WriteInt64(v int64) error {
	return binary.Write(b.buf, b.endian, v)
}

// 读 int64
func (b *ByteBuffer) ReadInt64() (int64, error) {
	var v int64
	err := binary.Read(b.buf, b.endian, &v)
	return v, err
}

// 写入字节数组
func (b *ByteBuffer) WriteBytes(data []byte) error {
	_, err := b.buf.Write(data)
	return err
}

// 读取指定长度的字节
func (b *ByteBuffer) ReadBytes(n int) ([]byte, error) {
	if b.buf.Len() < n {
		return nil, errors.New("not enough bytes")
	}
	data := make([]byte, n)
	_, err := b.buf.Read(data)
	return data, err
}

// 写 uint16
func (b *ByteBuffer) WriteUint16(v uint16) error {
	return binary.Write(b.buf, b.endian, v)
}

// 读 uint16
func (b *ByteBuffer) ReadUint16() (uint16, error) {
	var v uint16
	err := binary.Read(b.buf, b.endian, &v)
	return v, err
}

// 修改 WriteString/ReadStringWithLen 用 uint16 作为长度
// 写入带长度前缀的字符串（长度用uint16）
func (b *ByteBuffer) WriteString(s string) error {
	length := uint16(len(s))
	if err := b.WriteUint16(length); err != nil {
		return err
	}
	return b.WriteBytes([]byte(s))
}

// 读取带长度前缀的字符串
func (b *ByteBuffer) ReadString() (string, error) {
	length, err := b.ReadUint16()
	if err != nil {
		return "", err
	}
	data, err := b.ReadBytes(int(length))
	return string(data), err
}

// 重置缓冲区
func (b *ByteBuffer) Reset() {
	b.buf.Reset()
}

// 清空缓冲区，便于销毁调用
func (b *ByteBuffer) Clear() {
	b.buf = bytes.NewBuffer(nil)
}
func (b *ByteBuffer) Len() int {
	return b.buf.Len()
}
func (b *ByteBuffer) Next(n int) []byte {
	return b.buf.Next(n)
}
