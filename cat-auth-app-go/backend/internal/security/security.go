// Package security maneja el hashing de contraseñas (bcrypt) y los tokens JWT.
package security

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// DummyHash iguala tiempos de respuesta cuando el correo no existe (mitiga enumeración).
var DummyHash string

func init() {
	h, err := HashPassword("dummy-password-timing-attack")
	if err == nil {
		DummyHash = h
	}
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func VerifyPassword(password, hashed string) bool {
	if hashed == "" || len([]byte(password)) > 72 {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)) == nil
}

type TokenClaims struct {
	Type string `json:"type"`
	jwt.RegisteredClaims
}

// CreateAccessToken firma un JWT HS256 y devuelve (token, segundosDeExpiracion).
func CreateAccessToken(userID int64, secret string, expireMinutes int) (string, int, error) {
	now := time.Now().UTC()
	exp := now.Add(time.Duration(expireMinutes) * time.Minute)

	claims := TokenClaims{
		Type: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", 0, err
	}
	return signed, expireMinutes * 60, nil
}

// ParseAccessToken valida la firma y expiración del JWT y retorna el ID del usuario.
func ParseAccessToken(tokenStr, secret string) (int64, error) {
	claims := &TokenClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de firma inesperado: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid || claims.Type != "access" {
		return 0, fmt.Errorf("token inválido o expirado")
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return 0, fmt.Errorf("subject inválido en token")
	}
	return userID, nil
}
