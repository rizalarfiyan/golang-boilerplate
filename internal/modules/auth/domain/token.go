package domain

import "time"

type Pair struct {
	AccessToken, RefreshToken string
	ExpiresIn                 int64
}
type Claims struct {
	Subject, Role, SessionID string
	ExpiresAt                time.Time
}
