package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}
	return match, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  &jwt.NumericDate{Time: time.Now().UTC()},
		ExpiresAt: &jwt.NumericDate{Time: time.Now().Add(expiresIn).UTC()},
		Subject:   userID.String(),
	})

	tokenString, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) { return []byte(tokenSecret), nil })
	if err != nil {
		return uuid.Nil, err
	}

	subject, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.Nil, err
	}

	subjectUUID, err := uuid.Parse(subject)
	if err != nil {
		return uuid.Nil, err
	}

	return subjectUUID, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("authorization header not found")
	}

	expandedAuthHeader := strings.Split(authHeader, " ")
	if len(expandedAuthHeader) != 2 {
		return "", fmt.Errorf("invalid auth format")
	}

	headerKey := expandedAuthHeader[0]
	if !strings.EqualFold(headerKey, "bearer") {
		return "", fmt.Errorf("bearer header not found")
	}

	authToken := expandedAuthHeader[1]
	if authToken == "" {
		return "", fmt.Errorf("bearer is missing token")
	}

	return authToken, nil
}

func GetAPIKey(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("authorization header not found")
	}

	expandedAuthHeader := strings.Split(authHeader, " ")
	if len(expandedAuthHeader) != 2 {
		return "", fmt.Errorf("invalid auth format")
	}

	headerKey := expandedAuthHeader[0]
	if !strings.EqualFold(headerKey, "ApiKey") {
		return "", fmt.Errorf("apikey header not found")
	}

	apiKey := expandedAuthHeader[1]
	if apiKey == "" {
		return "", fmt.Errorf("apikey is missing token")
	}

	return apiKey, nil
}

func MakeRefreshToken() string {
	key := make([]byte, 32)
	_, err := rand.Read(key)
	if err != nil {
		return ""
	}

	return hex.EncodeToString(key)
}
