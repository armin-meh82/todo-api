package todo

import (
	"context"
	"errors"

	"github.com/armin-meh82/todo-api/internal/apperrors"
	"github.com/armin-meh82/todo-api/models"
	"gorm.io/gorm"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) CreateTodo(
	ctx context.Context,
	userID uint,
	req CreateTodoRequest,
) (*models.Todo, error) {

	todo := &models.Todo{
		Title:       req.Title,
		Description: req.Description,
		Completed:   false,
		UserID:      userID,
	}

	err := s.repository.Create(
		ctx,
		todo,
	)

	if err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *Service) GetTodos(
	ctx context.Context,
	userID uint,
) ([]models.Todo, error) {

	todos, err := s.repository.FindByUserID(
		ctx,
		userID,
	)

	if err != nil {
		return nil, err
	}

	return todos, nil
}

func (s *Service) GetTodo(
	ctx context.Context,
	todoID uint,
	userID uint,
) (*models.Todo, error) {

	todo, err := s.repository.FindByID(
		ctx,
		todoID,
	)

	if err != nil {

		if errors.Is(
			err,
			gorm.ErrRecordNotFound,
		) {
			return nil, apperrors.ErrNotFound
		}

		return nil, err
	}

	if todo.UserID != userID {
		return nil, apperrors.ErrForbidden
	}

	return todo, nil
}

func (s *Service) UpdateTodo(
	ctx context.Context,
	todoID uint,
	userID uint,
	req UpdateTodoRequest,
) (*models.Todo, error) {

	todo, err := s.repository.FindByID(
		ctx,
		todoID,
	)

	if err != nil {

		if errors.Is(
			err,
			gorm.ErrRecordNotFound,
		) {
			return nil, apperrors.ErrNotFound
		}

		return nil, err
	}

	if todo.UserID != userID {
		return nil, apperrors.ErrForbidden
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

	err = s.repository.Update(
		ctx,
		todo,
	)

	if err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *Service) DeleteTodo(
	ctx context.Context,
	todoID uint,
	userID uint,
) error {

	todo, err := s.repository.FindByID(
		ctx,
		todoID,
	)

	if err != nil {

		if errors.Is(
			err,
			gorm.ErrRecordNotFound,
		) {
			return apperrors.ErrNotFound
		}

		return err
	}

	if todo.UserID != userID {
		return apperrors.ErrForbidden
	}

	err = s.repository.Delete(
		ctx,
		todo,
	)

	if err != nil {
		return err
	}

	return nil
}
