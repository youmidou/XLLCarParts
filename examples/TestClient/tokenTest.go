package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("your_secret_key") //你的加密 key

// 你的 token 数据结构 ymd_authtoken
type AuthToken struct {
	UserID   int64  `json:"user_id"`   // 用户唯一标识
	DeviceId string `json:"device_id"` // 设备唯一标识
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// 生成 token（对象 → 字符串）
func GenerateToken(userID int64, role string) (string, error) {
	claims := AuthToken{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)), //设置过期时间
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

// 解析 token（字符串 → 对象），自动验证是否过期
func ParseToken(tokenStr string) (*AuthToken, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &AuthToken{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AuthToken)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

func main() {
	// 生成 Token
	tokenStr, _ := GenerateToken(12345, "admin")
	fmt.Println("Token:", tokenStr)

	// 解析 Token
	parsed, err := ParseToken(tokenStr)
	if err != nil {
		fmt.Println("解析失败:", err)
		return
	}

	fmt.Println("Token 对象:", parsed)
	fmt.Println("是否过期:", parsed.ExpiresAt.Time.Before(time.Now()))
}
