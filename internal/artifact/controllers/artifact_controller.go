package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/lucas-rech/museum-loan/internal/artifact/models"
	"github.com/lucas-rech/museum-loan/pkg/httputil"
)

type ArtifactService interface {
	CreateArtifact(ctx context.Context, artifact *models.Artifact) error
	GetArtifact(ctx context.Context, id int64) (*models.Artifact, error)
	GetAllArtifacts(ctx context.Context) ([]models.Artifact, error)
	UpdateArtifact(ctx context.Context, id int64, artifact *models.Artifact) error
	DeleteArtifact(ctx context.Context, id int64) error
}

type ArtifactController struct {
	artifactService ArtifactService
}

func NewArtifactController(as ArtifactService) *ArtifactController {
	return &ArtifactController{artifactService: as}
}

func (c *ArtifactController) RegisterRoutes(r *chi.Mux) {
	r.Route("/Artifacts", func(r chi.Router) {
		r.Post("", c.CreateArtifact)
		r.Get("/:id", c.GetArtifact)
		r.Get("", c.GetAllArtifacts)
		r.Patch("/:id", c.UpdateArtifact)
		r.Delete("/:id", c.DeleteArtifact)
	})
}

func (c *ArtifactController) CreateArtifact(w http.ResponseWriter, r *http.Request) {
	var Artifact models.Artifact

	if err := json.NewDecoder(r.Body).Decode(&Artifact); err != nil {
		httputil.JSONError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := c.artifactService.CreateArtifact(r.Context(), &Artifact); err != nil {
		httputil.JSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httputil.JSON(w, nil, http.StatusCreated)
	r.Body.Close()
}

func (c *ArtifactController) GetArtifact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.JSONError(w, "invalid Artifact id", http.StatusBadRequest)
		return
	}

	Artifact, err := c.artifactService.GetArtifact(r.Context(), id)
	if err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, Artifact, http.StatusOK)
	r.Body.Close()
}

func (c *ArtifactController) GetAllArtifacts(w http.ResponseWriter, r *http.Request) {
	Artifacts, err := c.artifactService.GetAllArtifacts(r.Context())
	if err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, Artifacts, http.StatusOK)
}

func (c *ArtifactController) UpdateArtifact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.JSONError(w, "invalid Artifact id", http.StatusBadRequest)
		return
	}

	var Artifact models.Artifact

	if err := json.NewDecoder(r.Body).Decode(&Artifact); err != nil {
		httputil.JSONError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := c.artifactService.UpdateArtifact(r.Context(), id, &Artifact); err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, nil, http.StatusNoContent)
}

func (c *ArtifactController) DeleteArtifact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.JSONError(w, "invalid Artifact id", http.StatusBadRequest)
		return
	}

	if err := c.artifactService.DeleteArtifact(r.Context(), id); err != nil {
		httputil.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	httputil.JSON(w, nil, http.StatusNoContent)
}
