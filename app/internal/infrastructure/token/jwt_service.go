package token

import (
	"errors"
	"fmt"
	"time"
	"todo_api/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

type Tokenizer struct {
	secret []byte

	domain.TokenService
}

func NewTokenizer(secret string) *Tokenizer {
	return &Tokenizer{
		secret: []byte(secret),
	}
}

func (T *Tokenizer) GenerateToken(user domain.User) (string, error) {
	claims := jwt.MapClaims{
		"email": user.Email,
		"name":  user.Name,
		"iat":   time.Now().Unix(),
		"nbf":   time.Now().Unix(),
		"exp":   time.Now().Add(72 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Подписываем токен
	tokenString, err := token.SignedString(T.secret)
	if err != nil {
		return "", fmt.Errorf("token not created: %w", err)
	}

	return tokenString, nil
}

func (T *Tokenizer) ValidateToken(tokenString string) (map[string]interface{}, error) {
	claims := jwt.MapClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		&claims,
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return T.secret, nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("parse token error: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	result := make(map[string]interface{})
	for key, value := range claims {
		result[key] = value
	}

	return result, nil
}
