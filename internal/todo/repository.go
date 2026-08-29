package todo

import (
	"context"

	"github.com/armin-meh82/todo-api/models"
	"gorm.io/gorm"
)

type Repository interface {
	Create(
		ctx context.Context,
		todo *models.Todo,
	) error

	FindByID(
		ctx context.Context,
		id uint,
	) (*models.Todo, error)

	FindByUserID(
		ctx context.Context,
		userID uint,
	) ([]models.Todo, error)

	Update(
		ctx context.Context,
		todo *models.Todo,
	) error

	Delete(
		ctx context.Context,
		todo *models.Todo,
	) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{
		db: db,
	}
}

func (r *repository) Create(
	ctx context.Context,
	todo *models.Todo,
) error {

	return r.db.
		WithContext(ctx).
		Create(todo).
		Error
}

func (r *repository) FindByID(
	ctx context.Context,
	id uint,
) (*models.Todo, error) {

	var todo models.Todo

	err := r.db.
		WithContext(ctx).
		First(&todo, id).
		Error

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (r *repository) FindByUserID(
	ctx context.Context,
	userID uint,
) ([]models.Todo, error) {

	var todos []models.Todo

	err := r.db.
		WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&todos).
		Error

	return todos, err
}

func (r *repository) Update(
	ctx context.Context,
	todo *models.Todo,
) error {

	return r.db.
		WithContext(ctx).
		Save(todo).
		Error
}

func (r *repository) Delete(
	ctx context.Context,
	todo *models.Todo,
) error {

	return r.db.
		WithContext(ctx).
		Delete(todo).
		Error
}
