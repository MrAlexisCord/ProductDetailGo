package persistence

import (
	"context"
	"gorm.io/gorm"
)

// IUnitOfWork provides transactional operations and repository factory
// Equivalent to .NET IUnitOfWork pattern
type IUnitOfWork interface {
	// Repository factory method - returns repository by entity name
	Repository(entityName string) interface{}

	// Transaction management
	Complete(ctx context.Context) error
	BeginTransaction(ctx context.Context) error
	CommitTransaction(ctx context.Context) error
	RollbackTransaction(ctx context.Context) error

	// Transaction state
	IsTransactionOpen() bool

	// Database access
	GetDatabase() *gorm.DB

	// Resource cleanup
	Close() error
}