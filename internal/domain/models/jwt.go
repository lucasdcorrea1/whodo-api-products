package models

import "github.com/golang-jwt/jwt/v4"

type UserClaims struct {
	Sub   string   `json:"sub"`
	Email string   `json:"email"`
	JTI   string   `json:"jti"`
	Roles []string `json:"http://schemas.microsoft.com/ws/2008/06/identity/claims/role"`

	jwt.RegisteredClaims
}
