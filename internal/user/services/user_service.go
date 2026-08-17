package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/lucas-rech/museum-loan/internal/user/models"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, id int64) (*models.User, error)
	GetAllUsers(ctx context.Context) ([]models.User, error)
	UpdateUser(ctx context.Context, id int64, user *models.User) error
	DeleteUser(ctx context.Context, id int64) error
}

type UserService struct {
	userRepo UserRepository
}

func NewUserService(ur UserRepository) *UserService {
	return &UserService{userRepo: ur}
}

func (u UserService) CreateUser(ctx context.Context, user *models.User) error {
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	if err := u.userRepo.CreateUser(ctx, user); err != nil {
		slog.Info("internal error", "error", err)

		return ErrInternalProcessing
	}

	return nil
}

func (u UserService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	users, err := u.userRepo.GetAllUsers(ctx)
	if err != nil {
		slog.Warn("internal error", "error", err)
		return nil, ErrInternalProcessing
	}

	slog.Info("users returned sucessfully")
	return users, nil
}

func (u UserService) GetUser(ctx context.Context, id int64) (*models.User, error) {
	user, err := u.userRepo.GetUser(ctx, id)
	if err != nil {
		slog.Warn("internal error", "error", err)
		return nil, ErrInternalProcessing
	}

	if user == nil {
		return nil, ErrUserNotExists
	}

	slog.Info("user returned sucessfully", "id", id)
	return user, nil
}

func (u UserService) UpdateUser(ctx context.Context, id int64, user *models.User) error {
	user.UpdatedAt = time.Now()

	if err := u.userRepo.UpdateUser(ctx, id, user); err != nil {
		slog.Warn("internal error", "error", err)
		return ErrInternalProcessing
	}

	slog.Info("user updated successfully", "id", id)
	return nil
}

func (u UserService) DeleteUser(ctx context.Context, id int64) error {
	if err := u.userRepo.DeleteUser(ctx, id); err != nil {
		slog.Warn("internal error", "error", err)
		return ErrInternalProcessing
	}

	slog.Info("user deleted successfully", "id", id)
	return nil
}

var ErrUserAlreadyExists = errors.New("user already exists")
var ErrInternalProcessing = errors.New("internal processing error")
var ErrUserNotExists = errors.New("user with this id does not exist")
