// Package token — JWT сессии (HS256). В токене только id пользователя и версия; роль читаем из БД.
package token

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const MinSecretLen = 32

type Service struct {
	secret []byte
	ttl    time.Duration
}

func New(secret string, ttl time.Duration) (*Service, error) {
	if len(secret) < MinSecretLen {
		return nil, fmt.Errorf("JWT_SECRET: нужно не меньше %d символов", MinSecretLen)
	}
	return &Service{secret: []byte(secret), ttl: ttl}, nil
}

type claims struct {
	Ver int `json:"ver"` // app_user.token_version: +1 → старые токены не работают
	jwt.RegisteredClaims
}

func (s *Service) Issue(userId int64, version int, now time.Time) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Ver: version,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userId, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	})
	str, err := t.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign: %w", err)
	}
	return str, nil
}

var ErrInvalid = errors.New("invalid token")

// Parse — подпись, срок, алгоритм только HS256 (подмену на "none"/RS256 отвергаем).
func (s *Service) Parse(str string) (userId int64, version int, err error) {
	c := &claims{}
	_, err = jwt.ParseWithClaims(str, c, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || slices.Contains(c.Audience, deviceAud) {
		// токен устройства (2FA) — не сессия: им не войти
		return 0, 0, ErrInvalid
	}
	userId, err = strconv.ParseInt(c.Subject, 10, 64)
	if err != nil || userId <= 0 {
		return 0, 0, ErrInvalid
	}
	return userId, c.Ver, nil
}

func (s *Service) TTL() time.Duration { return s.ttl }

// ---- Токен устройства (2FA админа, решение 29): «этот браузер подтверждён в Telegram», 30 дней.
// Та же подпись, но свой aud: сессией его не выдать и наоборот.

const deviceAud = "device"

func (s *Service) IssueDevice(userId int64, version int, now time.Time, ttl time.Duration) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Ver: version,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userId, 10),
			Audience:  jwt.ClaimStrings{deviceAud},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	})
	str, err := t.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign device: %w", err)
	}
	return str, nil
}

// ParseDevice — только токен устройства (aud = device), подпись, срок.
func (s *Service) ParseDevice(str string) (userId int64, version int, err error) {
	c := &claims{}
	_, err = jwt.ParseWithClaims(str, c, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithAudience(deviceAud),
	)
	if err != nil {
		return 0, 0, ErrInvalid
	}
	userId, err = strconv.ParseInt(c.Subject, 10, 64)
	if err != nil || userId <= 0 {
		return 0, 0, ErrInvalid
	}
	return userId, c.Ver, nil
}
