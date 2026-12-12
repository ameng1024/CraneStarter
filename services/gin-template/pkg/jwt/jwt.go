package jwt

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrTokenExpired     = errors.New("token expired")
	ErrTokenInvalid     = errors.New("token invalid")
	ErrTokenMalformed   = errors.New("token malformed")
	ErrTokenNotValidYet = errors.New("token not valid yet")
)

// Claims JWT 声明
type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	// Version 与 users.token_version 对齐；不相等说明 token 已被吊销
	Version int `json:"ver"`
	jwt.RegisteredClaims
}

// GenerateToken 生成 JWT token
// tokenVersion 来自 users.token_version，服务端改一次版本号就能让旧 token 失效
func GenerateToken(userID, username, role string, tokenVersion int, secret string, expireSeconds int) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		Version:  tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireSeconds) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken 解析 JWT token
func ParseToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		} else if errors.Is(err, jwt.ErrTokenMalformed) {
			return nil, ErrTokenMalformed
		} else if errors.Is(err, jwt.ErrTokenNotValidYet) {
			return nil, ErrTokenNotValidYet
		}
		return nil, ErrTokenInvalid
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		if claims.ExpiresAt == nil {
			return nil, ErrTokenInvalid
		}
		// Existing tokens predate jti. Hash the signed header and payload only.
		if claims.ID == "" {
			claims.ID = fmt.Sprintf("legacy-%x", sha256.Sum256([]byte(token.Raw[:strings.LastIndexByte(token.Raw, '.')])))
		}
		return claims, nil
	}

	return nil, ErrTokenInvalid
}
