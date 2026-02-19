package todo

import "context"

// ListRepository defines persistence operations for the List aggregate.
type ListRepository interface {
	Save(ctx context.Context, list List) error
	FindByID(ctx context.Context, id, userID string) (List, error)
	FindAllByUser(ctx context.Context, userID string) ([]List, error)
	Delete(ctx context.Context, id, userID string) error
}

// TodoRepository defines persistence operations for the Todo aggregate.
type TodoRepository interface {
	Save(ctx context.Context, todo Todo) error
	FindByID(ctx context.Context, id, userID string) (Todo, error)
	FindAllByList(ctx context.Context, listID, userID string) ([]Todo, error)
	Update(ctx context.Context, todo Todo) error
	Delete(ctx context.Context, id, userID string) error
}
