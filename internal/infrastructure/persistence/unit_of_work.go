package persistence

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	contracts "project/internal/application/contracts/persistence"
	appContracts "project/internal/application/contracts"
)

// UnitOfWork implements IUnitOfWork using GORM
// Equivalent to .NET Entity Framework UnitOfWork
type UnitOfWork struct {
	db           *gorm.DB
	tx           *gorm.DB
	repositories map[string]interface{}
	logger       appContracts.Logger
}

// NewUnitOfWork creates a new UnitOfWork instance
func NewUnitOfWork(db *gorm.DB, logger appContracts.Logger) contracts.IUnitOfWork {
	return &UnitOfWork{
		db:           db,
		repositories: make(map[string]interface{}),
		logger:       logger,
	}
}

// Repository returns a repository instance by entity name
// Equivalent to .NET Repository<TEntity>() method
func (uow *UnitOfWork) Repository(entityName string) interface{} {
	// Check if repository already exists in cache
	if repo, exists := uow.repositories[entityName]; exists {
		return repo
	}

	// Return nil for unknown entity types (no repositories currently configured)
	return nil
}

// Complete commits the current transaction
// Equivalent to .NET SaveChangesAsync()
func (uow *UnitOfWork) Complete(ctx context.Context) error {
	if uow.tx != nil {
		if err := uow.tx.WithContext(ctx).Commit().Error; err != nil {
			return fmt.Errorf("failed to commit transaction: %w", err)
		}
		uow.tx = nil // Reset transaction after commit
	}
	return nil
}

// BeginTransaction starts a new database transaction
func (uow *UnitOfWork) BeginTransaction(ctx context.Context) error {
	if uow.tx != nil {
		return fmt.Errorf("transaction already in progress")
	}

	tx := uow.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	uow.tx = tx
	// Clear repository cache to ensure they use the new transaction
	uow.repositories = make(map[string]interface{})
	return nil
}

// CommitTransaction commits the current transaction
func (uow *UnitOfWork) CommitTransaction(ctx context.Context) error {
	if uow.tx == nil {
		return fmt.Errorf("no transaction in progress")
	}

	if err := uow.tx.WithContext(ctx).Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	uow.tx = nil
	return nil
}

// RollbackTransaction rolls back the current transaction
func (uow *UnitOfWork) RollbackTransaction(ctx context.Context) error {
	if uow.tx == nil {
		return fmt.Errorf("no transaction in progress")
	}

	if err := uow.tx.WithContext(ctx).Rollback().Error; err != nil {
		return fmt.Errorf("failed to rollback transaction: %w", err)
	}

	uow.tx = nil
	return nil
}

// IsTransactionOpen returns true if a transaction is currently open
func (uow *UnitOfWork) IsTransactionOpen() bool {
	return uow.tx != nil
}

// Close performs cleanup operations
func (uow *UnitOfWork) Close() error {
	// Rollback any open transactions
	if uow.tx != nil {
		return uow.tx.Rollback().Error
	}
	return nil
}

// GetDatabase returns the current database instance
func (uow *UnitOfWork) GetDatabase() *gorm.DB {
	return uow.getDBInstance()
}

// getDBInstance returns the appropriate database instance
// (transaction if open, otherwise regular database)
func (uow *UnitOfWork) getDBInstance() *gorm.DB {
	if uow.tx != nil {
		return uow.tx
	}
	return uow.db
}