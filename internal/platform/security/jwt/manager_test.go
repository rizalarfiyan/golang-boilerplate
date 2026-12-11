package jwt_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	"github.com/rizalarfiyan/golang-boilerplate/internal/platform/security/jwt"
)

func TestTokenTypesAndClaims(t *testing.T) {
	cfg := &config.Config{JWTSecret: base64.StdEncoding.EncodeToString(make([]byte, 32)), JWTIssuer: "test", JWTAudience: "api", AccessTTL: time.Minute}
	m := jwt.New(cfg)
	pair, err := m.Issue(uuid.NewString(), "user", uuid.NewString(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		value, kind string
		valid       bool
	}{{pair.AccessToken, "access", true}, {pair.RefreshToken, "refresh", true}, {pair.AccessToken, "refresh", false}, {pair.RefreshToken, "access", false}, {pair.AccessToken + "tampered", "access", false}} {
		_, err = m.Validate(test.value, test.kind)
		if (err == nil) != test.valid {
			t.Fatalf("unexpected token validation %v", err)
		}
	}
	cfg.JWTIssuer = "other"
	if _, err = jwt.New(cfg).Validate(pair.AccessToken, "access"); err == nil {
		t.Fatal("issuer accepted")
	}
}
