package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct{
	gorm.Model
	Name string `json:"name" gorm:"not null"`
	Email string `json:"Email" gorm:"uniqueIndex;not null"`
	Password string `json:"-" gorm:"not null"`
	Role string `json:"role" gorm:"default:'user'"`
}

type CreateUserRequest struct{
	Name string `json:"name" validate:"required,min=2,max=100"`
	Email string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required, min=8"`
}

type UpdateUserRequest struct{
	Name string `json:"name" validate:"omitempty,min=2,max=100"`
	Email string `json:"email" validate:"omitempty,email"`
}

type LoginRequest struct{
	Email string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UserResponse struct{
	ID uint `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
	Role string `json:"role"`
	CreatedAt time.Time `json:"createdAt"`

}