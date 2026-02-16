package message

import (
	"testing"
)

func TestBuf(t *testing.T) {
	buf0 := NewByteBuffer(nil)
	buf0.WriteUint16(100)
	buf0.WriteUint32(123456)

	buf2 := NewByteBuffer(buf0.ToBytes())
	v1, _ := buf2.ReadUint16() // 100
	v2, _ := buf2.ReadUint32() // 123456
	bb := buf2.ToBytes()
	if v1 > 0 || v2 > 0 || bb != nil {

	}
}
