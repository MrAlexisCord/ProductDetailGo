package repositories

import (
	"context"
	"fmt"
	"reflect"

	"gorm.io/gorm"
	"project/internal/application/contracts"
)

// BaseRepository provides common CRUD operations for all entities
// This is the Go equivalent of IBaseRepository<T> from .NET
type BaseRepository[T any] interface {
	GetAll(ctx context.Context) ([]T, error)
	GetById(ctx context.Context, id uint) (*T, error)
	Create(ctx context.Context, entity *T) error
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id uint) error
	Count(ctx context.Context) (int64, error)
}

// baseRepositoryImpl implements BaseRepository interface
type baseRepositoryImpl[T any] struct {
	db     *gorm.DB
	logger contracts.Logger
}

// NewBaseRepository creates a new base repository instance
// This replicates the .NET BaseRepository<T> pattern
func NewBaseRepository[T any](db *gorm.DB, logger contracts.Logger) BaseRepository[T] {
	return &baseRepositoryImpl[T]{
		db:     db,
		logger: logger,
	}
}

// GetAll retrieves all entities of type T
func (r *baseRepositoryImpl[T]) GetAll(ctx context.Context) ([]T, error) {
	var entities []T
	
	result := r.db.WithContext(ctx).Find(&entities)
	if result.Error != nil {
		entityType := r.getEntityTypeName()
		r.logger.Error("Failed to get all entities", "entityType", entityType, "error", result.Error)
		return nil, fmt.Errorf("failed to get all %s: %w", entityType, result.Error)
	}

	r.logger.Debug("Retrieved all entities", "entityType", r.getEntityTypeName(), "count", len(entities))
	return entities, nil
}

// GetById retrieves an entity by its ID
func (r *baseRepositoryImpl[T]) GetById(ctx context.Context, id uint) (*T, error) {
	var entity T
	
	result := r.db.WithContext(ctx).First(&entity, id)
	if result.Error != nil {
		entityType := r.getEntityTypeName()
		if result.Error == gorm.ErrRecordNotFound {
			r.logger.Warn("Entity not found", "entityType", entityType, "id", id)
			return nil, fmt.Errorf("%s with id %d not found", entityType, id)
		}
		
		r.logger.Error("Failed to get entity by ID", "entityType", entityType, "id", id, "error", result.Error)
		return nil, fmt.Errorf("failed to get %s by id %d: %w", entityType, id, result.Error)
	}

	r.logger.Debug("Retrieved entity by ID", "entityType", r.getEntityTypeName(), "id", id)
	return &entity, nil
}

// Create inserts a new entity
func (r *baseRepositoryImpl[T]) Create(ctx context.Context, entity *T) error {
	result := r.db.WithContext(ctx).Create(entity)
	if result.Error != nil {
		entityType := r.getEntityTypeName()
		r.logger.Error("Failed to create entity", "entityType", entityType, "error", result.Error)
		return fmt.Errorf("failed to create %s: %w", entityType, result.Error)
	}

	r.logger.Debug("Entity created successfully", "entityType", r.getEntityTypeName())
	return nil
}

// Update modifies an existing entity
func (r *baseRepositoryImpl[T]) Update(ctx context.Context, entity *T) error {
	result := r.db.WithContext(ctx).Save(entity)
	if result.Error != nil {
		entityType := r.getEntityTypeName()
		r.logger.Error("Failed to update entity", "entityType", entityType, "error", result.Error)
		return fmt.Errorf("failed to update %s: %w", entityType, result.Error)
	}

	r.logger.Debug("Entity updated successfully", "entityType", r.getEntityTypeName())
	return nil
}

// Delete removes an entity by its ID
func (r *baseRepositoryImpl[T]) Delete(ctx context.Context, id uint) error {
	var entity T
	result := r.db.WithContext(ctx).Delete(&entity, id)
	if result.Error != nil {
		entityType := r.getEntityTypeName()
		r.logger.Error("Failed to delete entity", "entityType", entityType, "id", id, "error", result.Error)
		return fmt.Errorf("failed to delete %s with id %d: %w", entityType, id, result.Error)
	}

	if result.RowsAffected == 0 {
		entityType := r.getEntityTypeName()
		r.logger.Warn("No entity found to delete", "entityType", entityType, "id", id)
		return fmt.Errorf("%s with id %d not found for deletion", entityType, id)
	}

	r.logger.Debug("Entity deleted successfully", "entityType", r.getEntityTypeName(), "id", id)
	return nil
}

// Count returns the total number of entities
func (r *baseRepositoryImpl[T]) Count(ctx context.Context) (int64, error) {
	var count int64
	var entity T
	
	result := r.db.WithContext(ctx).Model(&entity).Count(&count)
	if result.Error != nil {
		entityType := r.getEntityTypeName()
		r.logger.Error("Failed to count entities", "entityType", entityType, "error", result.Error)
		return 0, fmt.Errorf("failed to count %s: %w", entityType, result.Error)
	}

	r.logger.Debug("Counted entities", "entityType", r.getEntityTypeName(), "count", count)
	return count, nil
}

// getEntityTypeName returns the type name for logging purposes
func (r *baseRepositoryImpl[T]) getEntityTypeName() string {
	var entity T
	return reflect.TypeOf(entity).Name()
}