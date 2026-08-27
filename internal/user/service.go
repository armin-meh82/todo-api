package user

import (
	"errors"

	"github.com/armin-meh82/todo-api/internal/auth"
	"github.com/armin-meh82/todo-api/models"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Register(
	username string,
	email string,
	password string,
) (*models.User, error) {

	existingUser, err := s.repository.FindByEmail(email)

	if err == nil && existingUser != nil {
		return nil, errors.New("email already exists")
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

	err = s.repository.Create(user)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) Login(
	email string,
	password string,
) (string, error) {

	user, err := s.repository.FindByEmail(email)

	if err != nil {
		return "", errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)

	if err != nil {
		return "", errors.New("invalid credentials")
	}

	token, err := auth.GenerateToken(user.ID)

	if err != nil {
		return "", err
	}

	return token, nil
}