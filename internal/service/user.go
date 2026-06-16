package service

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/subhamrit-bimali/go-demo/internal/model"
	"github.com/subhamrit-bimali/go-demo/internal/repository"
)

type UserService interface {
	Register(req model.CreateUserRequest) (*model.UserResponse, error)
	GetByID(id uint) (*model.UserResponse, error)
	GetAll(offset, limit int) ([]model.UserResponse, int64, error)
	// Update(id uint, req model.UpdateUserRequest)(*model.UserResponse, error)
	// Delete(id uint) error
	// Login(email, password string)(*model.User, error)
}

type userService struct {
	repo repository.UserRepository
}


func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) Register(req model.CreateUserRequest) (*model.UserResponse, error) {
	_, err := s.repo.FindByEmail(req.Email)
	if err == nil {
		return nil, fmt.Errorf("Email already exists: %w", err)
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("Failed to has password: %w", err)
	}
	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashed),
		Role:     "user",
	}
	if err := s.repo.Create(user); err != nil {
		return nil, fmt.Errorf("Failed to create user: %w", err)
	}
	return toResponse(user), nil
}

func (s *userService) GetByID(id uint) (*model.UserResponse, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("User not found, %w", err)
	}
	return toResponse(user), nil
}
func (s *userService) GetAll(offset, limit int) ([]model.UserResponse, int64, error) {
	users, total, err := s.repo.FindAll(offset, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("Database Error: %w", err)
	}
	responses := make([]model.UserResponse, len(users))
	for i, u := range users {
		responses[i] = *toResponse(&u)
	}
	return responses, total, nil
}

func toResponse(user *model.User) *model.UserResponse {
	return &model.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}
}
