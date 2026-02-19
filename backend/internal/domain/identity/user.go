// Package identity is a stub bounded context for user management.
// In v1, users are created implicitly. Full authentication (JWT, OAuth) will be
// added in a later iteration without touching the todo bounded context.
package identity

import "time"

// User is the aggregate root for the identity bounded context.
type User struct {
	ID        string
	CreatedAt time.Time
}

// NewUser creates a User aggregate. ID must be a pre-generated UUID.
func NewUser(id string) User {
	return User{
		ID:        id,
		CreatedAt: time.Now().UTC(),
	}
}
