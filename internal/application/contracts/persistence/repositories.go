package persistence

import (
	"context"
)

// IBaseRepository defines the base contract for all repositories
// This is equivalent to IBaseRepository<T> in .NET
type IBaseRepository[T any] interface {
	GetAll(ctx context.Context) ([]T, error)
	GetById(ctx context.Context, id uint) (*T, error)
	Create(ctx context.Context, entity *T) error
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id uint) error
	Count(ctx context.Context) (int64, error)
}