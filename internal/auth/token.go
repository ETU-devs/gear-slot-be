package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const Issuer = "gear-slot-api"

type Tokens struct {
	Secret string
	TTL    time.Duration
}

func (t Tokens) Issue(userID uint64) (string, string, time.Time, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", time.Time{}, err
	}
	id := hex.EncodeToString(b)
	now := time.Now()
	expires := now.Add(t.TTL).Truncate(time.Second)
	claims := jwt.RegisteredClaims{Issuer: Issuer, Audience: jwt.ClaimStrings{Issuer}, Subject: strconv.FormatUint(userID, 10), ID: id, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(expires)}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(t.Secret))
	return token, id, expires, err
}

func (t Tokens) Parse(raw string) (*jwt.RegisteredClaims, uint64, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) { return []byte(t.Secret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(Issuer), jwt.WithAudience(Issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil {
		return nil, 0, err
	}
	id, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil || id == 0 || len(claims.ID) != 64 || claims.IssuedAt == nil {
		return nil, 0, fmt.Errorf("некорректные claims")
	}
	return claims, id, nil
}
