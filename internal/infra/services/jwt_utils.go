package services

import (
	"errors"

	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"

	"github.com/gin-gonic/gin"
)

func GetUserClaims(c *gin.Context) (*models.UserClaims, error) {
	claims, exists := c.Get("userClaims")
	if !exists {
		return nil, errors.New("no user claims found in context")
	}
	userClaims, ok := claims.(*models.UserClaims)
	if !ok {
		return nil, errors.New("invalid user claims type")
	}
	return userClaims, nil
}
