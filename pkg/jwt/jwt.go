package jwt

import (
	"errors"
	"time"

	golangjwt "github.com/golang-jwt/jwt/v5"
	"github.com/yourorg/goapi/internal/config"
)

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Type   string `json:"type"`
	golangjwt.RegisteredClaims
}

type Pair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

func GeneratePair(userID, email, role string, cfg config.JWTConfig) (*Pair, error) {
	accessExpires := time.Now().Add(cfg.AccessTTL)
	access, err := sign(Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		Type:   "access",
		RegisteredClaims: golangjwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: golangjwt.NewNumericDate(accessExpires),
			IssuedAt:  golangjwt.NewNumericDate(time.Now()),
		},
	}, cfg.Secret)
	if err != nil {
		return nil, err
	}

	refresh, err := sign(Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		Type:   "refresh",
		RegisteredClaims: golangjwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: golangjwt.NewNumericDate(time.Now().Add(cfg.RefreshTTL)),
			IssuedAt:  golangjwt.NewNumericDate(time.Now()),
		},
	}, cfg.Secret)
	if err != nil {
		return nil, err
	}

	return &Pair{AccessToken: access, RefreshToken: refresh, ExpiresIn: int64(cfg.AccessTTL.Seconds())}, nil
}

func Validate(tokenString, secret string) (*Claims, error) {
	token, err := golangjwt.ParseWithClaims(tokenString, &Claims{}, func(token *golangjwt.Token) (any, error) {
		if _, ok := token.Method.(*golangjwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func sign(claims Claims, secret string) (string, error) {
	token := golangjwt.NewWithClaims(golangjwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
