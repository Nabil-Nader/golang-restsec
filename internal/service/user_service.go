package service

import (
	"errors"
	"fmt"

	"golang-restsec/internal/entity"
	"golang-restsec/internal/repository"

	"gorm.io/gorm"
)

// UserService interface defines user business logic methods
type UserService interface {
	CreateUser(name, email string) (*entity.User, error)
	GetUserByID(id uint) (*entity.User, error)
	GetUserByEmail(email string) (*entity.User, error)
	GetAllUsers(page, pageSize int) ([]entity.User, *PaginationInfo, error)
	UpdateUser(id uint, name, email string) (*entity.User, error)
	DeleteUser(id uint) error
	UserExists(email string) (bool, error)
}

// PaginationInfo holds pagination metadata
type PaginationInfo struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// userService implements UserService interface
type userService struct {
	userRepo repository.UserRepository
}

// NewUserService creates a new user service instance
func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user with validation
func (s *userService) CreateUser(name, email string) (*entity.User, error) {
	// Validate input
	if name == "" || email == "" {
		return nil, errors.New("name and email are required")
	}

	// Check if user already exists
	exists, err := s.UserExists(email)
	if err != nil {
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}
	if exists {
		return nil, errors.New("user with this email already exists")
	}

	// Create user entity
	user := &entity.User{
		Name:  name,
		Email: email,
	}

	// Save to database
	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUserByID retrieves a user by ID
func (s *userService) GetUserByID(id uint) (*entity.User, error) {
	if id == 0 {
		return nil, errors.New("invalid user ID")
	}

	user, err := s.userRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetUserByEmail retrieves a user by email
func (s *userService) GetUserByEmail(email string) (*entity.User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}

	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetAllUsers retrieves all users with pagination
func (s *userService) GetAllUsers(page, pageSize int) ([]entity.User, *PaginationInfo, error) {
	// Set default values
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Calculate offset
	offset := (page - 1) * pageSize

	// Get users
	users, err := s.userRepo.GetAll(pageSize, offset)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get users: %w", err)
	}

	// Get total count
	total, err := s.userRepo.Count()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to count users: %w", err)
	}

	// Calculate total pages
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	pagination := &PaginationInfo{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}

	return users, pagination, nil
}

// UpdateUser updates a user
func (s *userService) UpdateUser(id uint, name, email string) (*entity.User, error) {
	if id == 0 {
		return nil, errors.New("invalid user ID")
	}
	if name == "" || email == "" {
		return nil, errors.New("name and email are required")
	}

	// Get existing user
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Check if email is already taken by another user
	if user.Email != email {
		exists, err := s.UserExists(email)
		if err != nil {
			return nil, fmt.Errorf("failed to check user existence: %w", err)
		}
		if exists {
			return nil, errors.New("email is already taken by another user")
		}
	}

	// Update user fields
	user.Name = name
	user.Email = email

	// Save changes
	if err := s.userRepo.Update(user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

// DeleteUser deletes a user
func (s *userService) DeleteUser(id uint) error {
	if id == 0 {
		return errors.New("invalid user ID")
	}

	// Check if user exists
	_, err := s.userRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Delete user
	if err := s.userRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// UserExists checks if a user exists by email
func (s *userService) UserExists(email string) (bool, error) {
	_, err := s.userRepo.GetByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}