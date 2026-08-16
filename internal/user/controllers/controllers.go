package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type UserController struct {
}

func NewUserController() *UserController {
	return &UserController{}
}

func (c *UserController) RegisterRoutes(r *chi.Mux) {
	r.Route("/users", func(r chi.Router) {
		r.Post("", c.CreateUser)
		r.Get("/:id", c.GetUser)
		r.Get("", c.GetAllUsers)
		r.Patch("/:id", c.UpdateUser)
		r.Delete("/:id", c.DeleteUser)
	})
}

func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
}

func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
}

func (c *UserController) GetAllUsers(w http.ResponseWriter, r *http.Request) {
}

func (c *UserController) UpdateUser(w http.ResponseWriter, r *http.Request) {
}

func (c *UserController) DeleteUser(w http.ResponseWriter, r *http.Request) {
}
