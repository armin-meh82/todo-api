package todo

import (
	"errors"

	"github.com/armin-meh82/todo-api/models"
	_"gorm.io/gorm"
)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) CreateTodo(
	userID uint,
	req CreateTodoRequest,
) (*models.Todo, error) {

	todo := &models.Todo{
		Title:       req.Title,
		Description: req.Description,
		UserID:      userID,
		Completed:   false,
	}

	err := s.repository.Create(todo)

	if err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *Service) GetTodos(
	userID uint,
) ([]models.Todo, error) {

	return s.repository.FindByUserID(userID)
}

func (s *Service) GetTodo(
	todoID uint,
	userID uint,
) (*models.Todo, error) {

	todo, err := s.repository.FindByID(todoID)

	if err != nil {
		return nil, err
	}

	if todo.UserID != userID {
		return nil, errors.New("forbidden")
	}

	return todo, nil
}


func (s *Service) UpdateTodo(
	todoID uint,
	userID uint,
	req UpdateTodoRequest,
) (*models.Todo, error) {

	todo, err := s.repository.FindByID(todoID)

	if err != nil {
		return nil, err
	}

	if todo.UserID != userID {
		return nil, errors.New("forbidden")
	}

	if req.Title != nil {
		todo.Title = *req.Title
	}

	if req.Description != nil {
		todo.Description = *req.Description
	}

	if req.Completed != nil {
		todo.Completed = *req.Completed
	}

	err = s.repository.Update(todo)

	if err != nil {
		return nil, err
	}

	return todo, nil
}




func (s *Service) DeleteTodo(
	todoID uint,
	userID uint,
) error {

	todo, err := s.repository.FindByID(todoID)

	if err != nil {
		return err
	}

	if todo.UserID != userID {
		return errors.New("forbidden")
	}

	return s.repository.Delete(todo)
}