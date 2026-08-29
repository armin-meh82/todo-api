package user

import (
	"context"

	"github.com/armin-meh82/todo-api/models"
	"gorm.io/gorm"
)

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
	user *models.User,
) error {
	return r.db.
		WithContext(ctx).
		Create(user).
		Error
}

func (r *repository) FindByEmail(
	ctx context.Context,
	email string,
) (*models.User, error) {
	var user models.User

	err := r.db.
		WithContext(ctx).
		Where("email = ?", email).
		First(&user).
		Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) FindByID(
	ctx context.Context,
	id uint,
) (*models.User, error) {
	var user models.User

	err := r.db.
		WithContext(ctx).
		First(&user, id).
		Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

type Repository interface {
	Create(
		ctx context.Context,
		user *models.User,
	) error

	FindByEmail(
		ctx context.Context,
		email string,
	) (*models.User, error)

	FindByID(
		ctx context.Context,
		id uint,
	) (*models.User, error)
}
