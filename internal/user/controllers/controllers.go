package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/lucas-rech/museum-loan/internal/pkg/httputil"
	"github.com/lucas-rech/museum-loan/internal/user/controllers/models"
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

func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		httputil.JSONError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := c.userService.CreateUser(r.Context(), &user); err != nil {
		httputil.JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httputil.JSON(w, nil, http.StatusCreated)
	r.Body.Close()
}

func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.JSONError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	user, err := c.userService.GetUser(r.Context(), id)
	if err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, user, http.StatusOK)
	r.Body.Close()
}

func (c *UserController) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := c.userService.GetAllUsers(r.Context())
	if err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, users, http.StatusOK)
	r.Body.Close()
}

func (c *UserController) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.JSONError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		httputil.JSONError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := c.userService.UpdateUser(r.Context(), id, &user); err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, nil, http.StatusNoContent)
	r.Body.Close()
}

func (c *UserController) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.JSONError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	if err := c.userService.DeleteUser(r.Context(), id); err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, nil, http.StatusNoContent)
}
