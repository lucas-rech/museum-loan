package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type LoanController struct {
}

func NewLoanController() *LoanController {
	return &LoanController{}
}

func (c *LoanController) RegisterRoutes(r *chi.Mux) {
	r.Route("/loans", func(r chi.Router) {
		r.Post("", c.CreateLoan)
		r.Get("/:id", c.GetLoan)
		r.Get("", c.GetAllLoans)
		r.Patch("/:id", c.UpdateLoan)
		r.Delete("/:id", c.DeleteLoan)
	})
}

func (c *LoanController) CreateLoan(w http.ResponseWriter, r *http.Request) {
}

func (c *LoanController) GetLoan(w http.ResponseWriter, r *http.Request) {
}

func (c *LoanController) GetAllLoans(w http.ResponseWriter, r *http.Request) {
}

func (c *LoanController) UpdateLoan(w http.ResponseWriter, r *http.Request) {
}

func (c *LoanController) DeleteLoan(w http.ResponseWriter, r *http.Request) {
}
