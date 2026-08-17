package dto

import (
	"time"

	"github.com/lucas-rech/museum-loan/internal/user/models"
)

type UpdateUsereRequest struct {
	Name      string    `json:"name"`
	Email     string    `json:"email" validate:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

func (dto *UpdateUsereRequest) ToDomain() *models.User {
	return &models.User{
		Name:      dto.Name,
		Email:     dto.Email,
		CreatedAt: dto.CreatedAt,
	}
}
