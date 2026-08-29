package user

import (
	"context"
	"errors"

	"github.com/armin-meh82/todo-api/internal/apperrors"
	"github.com/armin-meh82/todo-api/internal/auth"
	"github.com/armin-meh82/todo-api/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	repository Repository
	jwtSecret  string
}

func NewService(
	repository Repository,
	jwtSecret string,
) *Service {
	return &Service{
		repository: repository,
		jwtSecret:  jwtSecret,
	}
}

func (s *Service) Register(
	ctx context.Context,
	username string,
	email string,
	password string,
) (*models.User, error) {

	existingUser, err := s.repository.FindByEmail(
		ctx,
		email,
	)

	if err == nil && existingUser != nil {
		return nil, apperrors.ErrConflict
	}

	if err != nil &&
		!errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := s.repository.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {

	user, err := s.repository.FindByEmail(
		ctx,
		email,
	)

	if err != nil {

		if errors.Is(
			err,
			gorm.ErrRecordNotFound,
		) {
			return "", apperrors.ErrUnauthorized
		}

		return "", err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)

	if err != nil {
		return "", apperrors.ErrUnauthorized
	}

	token, err := auth.GenerateJWT(
		user.ID,
		s.jwtSecret,
	)

	if err != nil {
		return "", err
	}

	return token, nil
}
