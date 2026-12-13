// Package auth handles passwords and JWT access tokens.
package auth

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	usernameRe      = regexp.MustCompile(`^[A-Za-z0-9_.\-]{3,32}$`)
)

// ValidateUsername returns a Russian message or "" if the username is fine.
func ValidateUsername(u string) string {
	if !usernameRe.MatchString(u) {
		return "Логин: от 3 до 32 символов — латинские буквы, цифры, «_», «.», «-»"
	}
	return ""
}

// ValidatePassword returns a Russian message or "" if the password is fine.
func ValidatePassword(p string) string {
	n := utf8.RuneCountInString(p)
	if n < 6 || len(p) > 72 { // bcrypt only uses the first 72 bytes
		return "Пароль: от 6 символов и не длиннее 72 байт"
	}
	return ""
}

func HashPassword(p string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(h), err
}

func CheckPassword(hash, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

// dummyHash is compared against when a user does not exist, so that login
// timing does not reveal whether a username is registered.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equalizer"), bcrypt.DefaultCost)

func CheckDummy(p string) { _ = bcrypt.CompareHashAndPassword(dummyHash, []byte(p)) }

type Tokens struct {
	secret []byte
	ttl    time.Duration
}

func NewTokens(secret string, ttl time.Duration) *Tokens {
	return &Tokens{secret: []byte(secret), ttl: ttl}
}

// GuestTTL is the lifetime of anonymous session tokens: the token is the
// only key to a guest account, so it lives long and is refreshed on use.
const GuestTTL = 365 * 24 * time.Hour

// Issue returns a signed token for userID and its expiry.
func (t *Tokens) Issue(userID int64, now time.Time) (string, time.Time, error) {
	return t.IssueTTL(userID, now, t.ttl)
}

// IssueTTL is Issue with an explicit lifetime.
func (t *Tokens) IssueTTL(userID int64, now time.Time, ttl time.Duration) (string, time.Time, error) {
	exp := now.Add(ttl)
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(exp),
		Issuer:    "gomafia",
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	return s, exp, err
}

// Parse validates the token and returns the user ID.
func (t *Tokens) Parse(token string) (int64, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer("gomafia"),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidToken
	}
	return id, nil
}
