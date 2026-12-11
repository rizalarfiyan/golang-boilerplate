package domain

import "time"

type User struct {
	ID, Name, Email, Role string
	CreatedAt, UpdatedAt  time.Time
}
type Actor struct{ ID, Role string }

func (a Actor) CanAccess(id string) bool { return a.Role == "admin" || a.ID == id }
