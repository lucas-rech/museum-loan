package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/lucas-rech/museum-loan/internal/loan/models"
	"github.com/lucas-rech/museum-loan/pkg/httputil"
)

type LoanService interface {
	CreateLoan(ctx context.Context, bookId, userId int64) (*models.Loan, error)
	ReturnArtifact(ctx context.Context, artifactId int64) error
	GetLoan(ctx context.Context, id int64) (*models.Loan, error)
	GetUserLoans(ctx context.Context, userId int64) ([]models.Loan, error)
	GetAllLoans(ctx context.Context) ([]models.Loan, error)
}

type LoanController struct {
	loanService LoanService
}

func NewLoanController(ls LoanService) *LoanController {
	return &LoanController{loanService: ls}
}

func (c *LoanController) RegisterRoutes(r *chi.Mux) {
	r.Route("/loans", func(r chi.Router) {
		r.Post("", c.CreateLoan)
		r.Get("/:id", c.GetLoan)
		r.Get("", c.GetAllLoans)
		r.Get("/user/:id", c.GetUserLoans)
		r.Patch("/:id", c.UpdateReturnArtifact)
	})
}

func (c *LoanController) CreateLoan(w http.ResponseWriter, r *http.Request) {
	var request struct {
		BookID int64 `json:"bookId"`
		UserID int64 `json:"userId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httputil.JSONError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	loan, err := c.loanService.CreateLoan(r.Context(), request.BookID, request.UserID)
	if err != nil {
		httputil.JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httputil.JSON(w, loan, http.StatusCreated)
}

func (c *LoanController) GetLoan(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.JSONError(w, "invalid loan id", http.StatusBadRequest)
		return
	}

	loan, err := c.loanService.GetLoan(r.Context(), id)
	if err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, loan, http.StatusOK)
}

func (c *LoanController) GetAllLoans(w http.ResponseWriter, r *http.Request) {
	loans, err := c.loanService.GetAllLoans(r.Context())
	if err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, loans, http.StatusOK)
}

func (c *LoanController) GetUserLoans(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.JSONError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	loans, err := c.loanService.GetUserLoans(r.Context(), id)
	if err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, loans, http.StatusOK)
}

func (c *LoanController) UpdateReturnArtifact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.JSONError(w, "invalid artifact id", http.StatusBadRequest)
		return
	}

	if err := c.loanService.ReturnArtifact(r.Context(), id); err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, nil, http.StatusAccepted)
}
