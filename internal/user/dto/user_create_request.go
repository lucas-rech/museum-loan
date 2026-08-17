package dto

import (
	"github.com/lucas-rech/museum-loan/internal/user/models"
)

type CreateUserRequest struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
}

func (dto *CreateUserRequest) ToDomain() *models.User {
	return &models.User{
		Name:  dto.Name,
		Email: dto.Email,
	}
}
