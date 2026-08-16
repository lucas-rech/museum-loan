package controllers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ArtifactController struct {
}

func NewArtifactController() *ArtifactController {
	return &ArtifactController{}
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
}

func (c *ArtifactController) GetArtifact(w http.ResponseWriter, r *http.Request) {
}

func (c *ArtifactController) GetAllArtifacts(w http.ResponseWriter, r *http.Request) {
}

func (c *ArtifactController) UpdateArtifact(w http.ResponseWriter, r *http.Request) {
}

func (c *ArtifactController) DeleteArtifact(w http.ResponseWriter, r *http.Request) {
}
