package token

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mikail-tommard/team-manager/services/identity/internal/domain"
)

var (
	ErrSecretRequired = errors.New("secret is required")
)

type Claims struct {
	ID   int64       `json:"id"`
	Role domain.Role `json:"role"`
	jwt.RegisteredClaims
}

type Config struct {
	Secret    []byte
	AccessTTL time.Duration
	Issuer    string
}

type Service struct {
	secret    []byte
	accessTTL time.Duration
	issuer    string
}

func NewServiceJWT(cfg Config) (*Service, error) {
	if len(cfg.Secret) == 0 {
		return nil, ErrSecretRequired
	}

	if cfg.AccessTTL == 0 {
		cfg.AccessTTL = 15 * time.Minute
	}

	if cfg.Issuer == "" {
		return nil, errors.New("issuer is required")
	}

	return &Service{
		secret:    cfg.Secret,
		accessTTL: cfg.AccessTTL,
		issuer:    cfg.Issuer,
	}, nil
}

func (s *Service) GenerateToken(id int64, role domain.Role) (string, error) {
	if id == 0 {
		return "", errors.New("id is required")
	}

	if role == "" {
		return "", errors.New("role is required")
	}
	now := time.Now()
	claims := Claims{
		ID:   id,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   strconv.FormatInt(id, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

func (s *Service) ParseToken(tokenStr string) (*Claims, error) {
	tok, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		method, ok := t.Method.(*jwt.SigningMethodHMAC)
		if !ok || method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := tok.Claims.(*Claims)
	if !ok || !tok.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
