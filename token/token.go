package token

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	Username string `json:"username"`
	Position string `json:"position"`
	Role     uint8  `json:"role"`
	jwt.RegisteredClaims
}

func signingKey() ([]byte, error) {
	key := os.Getenv("JWT_SECRET")
	if len(key) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be set to at least 32 bytes")
	}
	return []byte(key), nil
}

func ValidateSecret() error {
	_, err := signingKey()
	return err
}

func GenerateToken(username string, position string, role uint8) (string, error) {
	key, err := signingKey()
	if err != nil {
		return "", err
	}

	// Set custom and registered claims
	claims := &CustomClaims{
		Username: username,
		Position: position,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(14 * time.Hour)),
		},
	}

	// Create the token with the specified algorithm and claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token with the secret key
	tokenString, err := token.SignedString(key)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func VerifyToken(tokenString string) (*CustomClaims, error) {
	key, err := signingKey()
	if err != nil {
		return nil, err
	}

	// Parse the token and validate its signature and claims
	token, err := jwt.ParseWithClaims(
		tokenString,
		&CustomClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return key, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)

	if err != nil {
		return nil, err
	}

	// Cast the token claims to the custom claims type
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	} else {
		return nil, fmt.Errorf("invalid token")
	}
}
