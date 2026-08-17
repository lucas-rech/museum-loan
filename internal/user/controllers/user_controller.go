package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"github.com/lucas-rech/museum-loan/internal/user/dto"
	"github.com/lucas-rech/museum-loan/internal/user/models"
	h "github.com/lucas-rech/museum-loan/pkg/httputil"
)

type UserController struct {
	userService UserService
}

type UserService interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, id int64) (*models.User, error)
	GetAllUsers(ctx context.Context) ([]models.User, error)
	UpdateUser(ctx context.Context, id int64, user *models.User) error
	DeleteUser(ctx context.Context, id int64) error
}

func NewUserController(uc UserService) *UserController {
	return &UserController{userService: uc}
}

func (c *UserController) RegisterRoutes(r *chi.Mux) {
	r.Route("/users", func(r chi.Router) {
		r.Post("", c.CreateUser)
		r.Get("/{id}", c.GetUser)
		r.Get("", c.GetAllUsers)
		r.Patch("/{id}", c.UpdateUser)
		r.Delete("/{id}", c.DeleteUser)
	})
}

var validate = validator.New()

func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user dto.CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		h.JSONError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(user); err != nil {
		h.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := c.userService.CreateUser(r.Context(), user.ToDomain()); err != nil {
		h.JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.JSON(w, nil, http.StatusCreated)
}

func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.JSONError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	user, err := c.userService.GetUser(r.Context(), id)
	if err != nil {
		h.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.JSON(w, user, http.StatusOK)
}

func (c *UserController) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := c.userService.GetAllUsers(r.Context())
	if err != nil {
		h.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.JSON(w, users, http.StatusOK)
}

func (c *UserController) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.JSONError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	var user dto.UpdateUsereRequest

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		h.JSONError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(user); err != nil {
		h.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := c.userService.UpdateUser(r.Context(), id, user.ToDomain()); err != nil {
		h.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.JSON(w, nil, http.StatusNoContent)
}

func (c *UserController) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.JSONError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	if err := c.userService.DeleteUser(r.Context(), id); err != nil {
		h.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.JSON(w, nil, http.StatusNoContent)
}
