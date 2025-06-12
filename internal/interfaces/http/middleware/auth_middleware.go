package middleware

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

func AuthMiddleware(secret, externalURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		claims := &models.UserClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			log.Printf("Error parsing token: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		// req, err := http.NewRequest("GET", externalURL, nil)
		// if err != nil {
		// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create request for external validation"})
		// 	c.Abort()
		// 	return
		// }

		// req.Header.Set("Authorization", authHeader)
		// client := &http.Client{}
		// resp, err := client.Do(req)
		// if err != nil {
		// 	c.JSON(http.StatusUnauthorized, gin.H{"error": "external token validation failed"})
		// 	c.Abort()
		// 	return
		// }
		// defer resp.Body.Close()

		// if resp.StatusCode != http.StatusOK {
		// 	c.JSON(http.StatusUnauthorized, gin.H{"error": "external token validation failed"})
		// 	c.Abort()
		// 	return
		// }

		c.Set("userClaims", claims)
		c.Next()
	}
}
