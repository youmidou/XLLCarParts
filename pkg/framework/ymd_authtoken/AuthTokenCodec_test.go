package ymd_authtoken

import (
	"fmt"
	"testing"
	"time"
)

func TestGenerateToken(t *testing.T) {
	at := NewAuthTokenCodec([]byte("your_secret_key"))
	// 生成 Token
	tokenStr, _ := at.GenerateToken("12345", "admin")
	fmt.Println("Token:", tokenStr)

	// 解析 Token
	parsed, err := at.ParseToken(tokenStr)
	if err != nil {
		fmt.Println("解析失败:", err)
		return
	}
	at.IsExpiresAt(parsed)
	fmt.Println("Token 对象:", parsed)
	fmt.Println("是否过期:", parsed.ExpiresAt.Time.Before(time.Now()))
}
