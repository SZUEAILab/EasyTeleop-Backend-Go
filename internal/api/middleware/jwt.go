// internal/middleware/jwt.go
package middleware

import (
	"errors"
	"time"

	"EasyTeleop/configs"
	"github.com/golang-jwt/jwt/v5"
)

// CustomClaims 扩展JWT声明，添加自定义字段
type CustomClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken 生成JWT令牌
func GenerateToken(userID, username string) (string, error) {
	// 从配置读取过期时间（默认24小时）
	expireHours := configs.AppConfig.JWT.ExpireHours
	if expireHours <= 0 {
		expireHours = 24
	}

	// 构建声明
	claims := CustomClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "EasyTeleop",
		},
	}

	// 使用HS256算法签名
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(configs.AppConfig.JWT.Secret))
}

// ParseToken 解析并验证JWT令牌
func ParseToken(tokenStr string) (*CustomClaims, error) {
	// 解析令牌
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&CustomClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(configs.AppConfig.JWT.Secret), nil
		},
	)
	if err != nil {
		return nil, err
	}

	// 验证令牌有效性
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("无效的令牌")
}
