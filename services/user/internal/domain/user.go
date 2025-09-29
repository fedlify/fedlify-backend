package domain

import "time"

// User aggregates profile information.
type User struct {
	ID        string
	Email     string
	Name      string
	Avatar    string
	Provider  string
	CreatedAt time.Time
}
