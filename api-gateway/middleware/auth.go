package middleware

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

type JWTClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func JWTMiddleware() echo.MiddlewareFunc {
	config := echojwt.Config{
		SigningKey:  []byte(getJWTSecret()),
		TokenLookup: "header:Authorization:Bearer ,query:token",
		ContextKey:  "user",
		ErrorHandler: func(c echo.Context, err error) error {
			return c.JSON(401, map[string]interface{}{
				"error":   "Invalid or expired token",
				"message": err.Error(),
			})
		},
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return &JWTClaims{}
		},
	}

	return echojwt.WithConfig(config)
}

func GenerateJWT(userID, email string) (string, error) {
	claims := &JWTClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			// Set expiration to 24 hours
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	secret := getJWTSecret()
	return token.SignedString([]byte(secret))
}

func ExtractUserID(c echo.Context) string {
	user := c.Get("user")
	if user == nil {
		return ""
	}

	token, ok := user.(*jwt.Token)
	if !ok {
		return ""
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok {
		return ""
	}

	return claims.UserID
}

func ExtractUserEmail(c echo.Context) string {
	user := c.Get("user")
	if user == nil {
		return ""
	}

	token, ok := user.(*jwt.Token)
	if !ok {
		return ""
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok {
		return ""
	}

	return claims.Email
}

func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "fallback-secret-key-change-in-production"
	}
	return secret
}
