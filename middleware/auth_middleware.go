package middleware

import (
	"jwt-learning/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization Header missing",
			})

			c.Abort()
			return

		}

		tokenstring := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenstring, func(token *jwt.Token) (interface{}, error) {

			return utils.SecretKey, nil

		},
		)
		if err != nil || !token.Valid {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid Token",
			})

			c.Abort()
			return
		}

		// Extract Claims
		claims := token.Claims.(jwt.MapClaims)

		username := claims["username"]

		// Store username inside gin.Context
		c.Set(
			"username",
			username,
		)

		// Continue execution
		c.Next()
	}
}
