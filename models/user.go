package models

import (
	"errors"
	"time"
)

// User represents a user in our system
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// In-memory storage for demo purposes
var users []User
var nextID = 1

// GetAllUsers returns all users
func GetAllUsers() []User {
	return users
}

// GetUserByID returns a user by ID
func GetUserByID(id int) (*User, error) {
	for _, user := range users {
		if user.ID == id {
			return &user, nil
		}
	}
	return nil, errors.New("user not found")
}

// CreateUser creates a new user
func CreateUser(name, email string) *User {
	user := User{
		ID:        nextID,
		Name:      name,
		Email:     email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	users = append(users, user)
	nextID++
	return &user
}

// UpdateUser updates an existing user
func UpdateUser(id int, name, email string) (*User, error) {
	for i, user := range users {
		if user.ID == id {
			users[i].Name = name
			users[i].Email = email
			users[i].UpdatedAt = time.Now()
			return &users[i], nil
		}
	}
	return nil, errors.New("user not found")
}

// DeleteUser deletes a user by ID
func DeleteUser(id int) error {
	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			return nil
		}
	}
	return errors.New("user not found")
}