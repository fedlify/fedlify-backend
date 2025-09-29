package domain

import "time"

// User represents an authenticated platform user.
type User struct {
	ID        string
	Email     string
	Name      string
	Avatar    string
	Provider  string
	CreatedAt time.Time
}
