package jwt

import (
	"encoding/base64"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	authdomain "github.com/rizalarfiyan/golang-boilerplate/internal/modules/auth/domain"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
)

type Claims struct {
	jwt.RegisteredClaims
	Role      string `json:"role"`
	TokenType string `json:"token_type"`
	SessionID string `json:"session_id"`
}
type Pair = authdomain.Pair
type Manager struct {
	secret           []byte
	issuer, audience string
	accessTTL        time.Duration
}

func New(cfg *config.Config) *Manager {
	secret, _ := base64.StdEncoding.DecodeString(cfg.JWTSecret)
	return &Manager{secret, cfg.JWTIssuer, cfg.JWTAudience, cfg.AccessTTL}
}
func (m *Manager) Issue(userID, role, sessionID string, refreshExpiry time.Time) (Pair, error) {
	now := time.Now().UTC()
	accessExpiry := now.Add(m.accessTTL)
	access, err := m.sign(userID, role, sessionID, "access", now, accessExpiry)
	if err != nil {
		return Pair{}, err
	}
	refresh, err := m.sign(userID, role, sessionID, "refresh", now, refreshExpiry)
	return Pair{AccessToken: access, RefreshToken: refresh, ExpiresIn: int64(m.accessTTL.Seconds())}, err
}
func (m *Manager) sign(userID, role, sessionID, kind string, now, expiry time.Time) (string, error) {
	claims := Claims{RegisteredClaims: jwt.RegisteredClaims{Subject: userID, Issuer: m.issuer, Audience: jwt.ClaimStrings{m.audience}, IssuedAt: jwt.NewNumericDate(now), NotBefore: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(expiry), ID: uuid.NewString()}, Role: role, TokenType: kind, SessionID: sessionID}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}
func (m *Manager) Validate(value, kind string) (authdomain.Claims, error) {
	var claims Claims
	token, err := jwt.ParseWithClaims(value, &claims, func(*jwt.Token) (any, error) { return m.secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(m.issuer), jwt.WithAudience(m.audience), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !token.Valid || claims.TokenType != kind || claims.IssuedAt == nil || claims.NotBefore == nil || claims.ID == "" {
		return authdomain.Claims{}, apperror.Denied()
	}
	if _, err = uuid.Parse(claims.Subject); err != nil {
		return authdomain.Claims{}, apperror.Denied()
	}
	if _, err = uuid.Parse(claims.SessionID); err != nil {
		return authdomain.Claims{}, apperror.Denied()
	}
	return authdomain.Claims{Subject: claims.Subject, Role: claims.Role, SessionID: claims.SessionID, ExpiresAt: claims.ExpiresAt.Time}, nil
}
