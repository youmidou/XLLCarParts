package ymd_authtoken

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("your_secret_key") //你的加密 key

// 你的 token 数据结构 ymd_authtoken
type AuthToken struct {
	UserID   string `json:"user_id"`   // 用户唯一标识
	GameId   string `json:"gameId"`    //授权到指定game服务器
	DeviceId string `json:"device_id"` // 设备唯一标识
	jwt.RegisteredClaims
}

/*
	登录授权token生成和解析器

author:yh 2025.12.11
规则:
*/
type AuthTokenCodec struct {
	secretKey []byte // 用于Token签名的密钥
}

// var secretKey = []byte("your_secret_key")
func NewAuthTokenCodec(secretKey []byte) *AuthTokenCodec {
	return &AuthTokenCodec{
		secretKey: secretKey,
	}
}

// 生成 token（对象 → 字符串）
func (t *AuthTokenCodec) GenerateToken(userID string, gameId string) (string, error) {
	claims := AuthToken{
		UserID: userID,
		GameId: gameId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(5 * time.Minute)), //设置过期时间,有效期5分钟
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

// 解析 token（字符串 → 对象），自动验证是否过期
func (t *AuthTokenCodec) ParseToken(tokenStr string) (*AuthToken, error) {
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
func (t *AuthTokenCodec) IsExpiresAt(authToken *AuthToken) bool {
	return authToken.ExpiresAt.Time.Before(time.Now())
}
