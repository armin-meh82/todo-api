package todo

import (
	"github.com/armin-meh82/todo-api/models"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(todo *models.Todo) error {
	return r.db.Create(todo).Error
}

func (r *Repository) FindByID(id uint) (*models.Todo, error) {
	var todo models.Todo

	err := r.db.First(&todo, id).Error

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (r *Repository) FindByUserID(userID uint) ([]models.Todo, error) {
	var todos []models.Todo

	err := r.db.
		Where("user_id = ?", userID).
		Find(&todos).Error

	return todos, err
}

func (r *Repository) Update(todo *models.Todo) error {
	return r.db.Save(todo).Error
}

func (r *Repository) Delete(todo *models.Todo) error {
	return r.db.Delete(todo).Error
}