package identity

import "context"

// UserRepository defines persistence operations for the User aggregate.
type UserRepository interface {
	Save(ctx context.Context, user User) error
	FindByID(ctx context.Context, id string) (User, error)
	Exists(ctx context.Context, id string) (bool, error)
}
