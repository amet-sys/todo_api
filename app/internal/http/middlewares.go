package handlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func (h *Handlers) AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Получаем токен из куки или заголовка
		tokenString, err := c.Cookie("token")
		log.Println(tokenString)
		if err != nil {
			c.Redirect(http.StatusFound, "/") // Перенаправляем на главную
			c.Abort()
			return
		}

		if tokenString == "" {
			c.Redirect(http.StatusFound, "/") // Перенаправляем на главную
			c.Abort()
			return
		}

		// Проверяем токен
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.Redirect(http.StatusFound, "/")
			c.Abort()
			return
		}

		// Если токен валиден, продолжаем
		c.Next()
	}
}
