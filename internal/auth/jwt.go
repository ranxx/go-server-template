package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/utils"
)

const (
	issuer = "jellyfish"
)

// Token JWT Token
type Token struct {
	ID    string             `json:"id"`
	Name  string             `json:"name"`
	Email string             `json:"email"`
	Value string             `json:"value"`
	Type  constants.UserType `json:"type"`
}

// GenerateJWT generate JWT token
func GenerateJWT(user *models.User) (string, error) {
	exp := time.Now().Add(time.Duration(config.GetConfig().Jwt.Expired) * time.Second).Unix()
	if config.GetConfig().Jwt.Expired > 0 {
		exp = time.Now().Add(time.Duration(exp) * time.Second).Unix()
	}

	claims := jwt.MapClaims{
		"user_id": user.GetID(),
		"name":    user.Name,
		"email":   user.Email,
		"exp":     exp,
		"iat":     time.Now().Unix(),
		"iss":     issuer,
		"sub":     user.GetID(),
		"value":   utils.Hash(user.Pwd),
		"type":    user.Type,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.GetConfig().Jwt.Token))
}

// VerifyJWT verify JWT token
func VerifyJWT(tokenString string) (*Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.GetConfig().Jwt.Token), nil
	})

	if err != nil {
		return nil, fmt.Errorf("parse token error: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	iss, err := claims.GetIssuer()
	if err != nil || iss != issuer {
		return nil, fmt.Errorf("invalid token issuer")
	}

	user := &Token{
		ID:    claims["user_id"].(string),
		Name:  claims["name"].(string),
		Email: claims["email"].(string),
		Value: claims["value"].(string),
	}
	if v := claims["type"]; v != nil {
		typeFloat, ok := claims["type"].(float64)
		if ok {
			user.Type = constants.UserType(int64(typeFloat))
		}
	}

	return user, nil
}
