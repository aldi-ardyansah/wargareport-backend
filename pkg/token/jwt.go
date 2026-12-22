package token

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"os"
	"strconv"
	"time"
)

var ErrJWTSecretNotFound = errors.New("JWT secret not found")

type Claims struct {
	jwt.RegisteredClaims
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

func NewClaims(userID, role string) Claims {
	hours, err := strconv.Atoi(os.Getenv("JWT_EXPIRE_HOURS"))
	if err != nil || hours <= 0 {
		hours = 24
	}
	return Claims{UserID: userID, Role: role, RegisteredClaims: jwt.RegisteredClaims{Issuer: os.Getenv("JWT_ISSUER"), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(hours) * time.Hour)), IssuedAt: jwt.NewNumericDate(time.Now())}}
}

func (claims *Claims) GenJWT() (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", ErrJWTSecretNotFound
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func (claims *Claims) Decode(raw string) error {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return ErrJWTSecretNotFound
	}
	parsed, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	}, jwt.WithIssuer(os.Getenv("JWT_ISSUER")))
	if err != nil {
		return err
	}
	if !parsed.Valid {
		return errors.New("invalid token")
	}
	return nil
}
