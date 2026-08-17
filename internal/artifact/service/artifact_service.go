package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/lucas-rech/museum-loan/internal/artifact/models"
)

type ArtifactRepository interface {
	CreateArtifact(ctx context.Context, artifact *models.Artifact) error
	GetArtifact(ctx context.Context, id int64) (*models.Artifact, error)
	GetAllArtifacts(ctx context.Context) ([]models.Artifact, error)
	UpdateArtifact(ctx context.Context, id int64, artifact *models.Artifact) error
	DeleteArtifact(ctx context.Context, id int64) error
}

type ArtifactService struct {
	artifactRepo ArtifactRepository
}

func NewArtifactService(ar ArtifactRepository) ArtifactService {
	return ArtifactService{artifactRepo: ar}
}

func (a ArtifactService) CreateArtifact(ctx context.Context, artifact *models.Artifact) error {
	artifact.CreatedAt = time.Now()
	artifact.UpdatedAt = time.Now()

	if err := a.artifactRepo.CreateArtifact(ctx, artifact); err != nil {
		return ErrInternalProcessing
	}

	slog.Info("artifact created sucessfully")
	return nil
}

func (a ArtifactService) GetAllArtifacts(ctx context.Context) ([]models.Artifact, error) {
	artifacts, err := a.artifactRepo.GetAllArtifacts(ctx)
	if err != nil {
		return nil, ErrInternalProcessing
	}

	slog.Info("artifacts returned sucessfully")
	return artifacts, nil
}

func (a ArtifactService) GetArtifact(ctx context.Context, id int64) (*models.Artifact, error) {
	artifact, err := a.artifactRepo.GetArtifact(ctx, id)
	if err != nil {
		slog.Warn("internal error", "error", err)
		return nil, ErrInternalProcessing
	}

	if artifact == nil {
		slog.Warn("artifact not exists", "error", err)
		return nil, ErrArtifactNotExists
	}

	slog.Info("artifact returned sucessfully", "id", id)
	return artifact, nil
}

func (a ArtifactService) UpdateArtifact(ctx context.Context, id int64, artifact *models.Artifact) error {
	artifact.UpdatedAt = time.Now()

	if err := a.artifactRepo.UpdateArtifact(ctx, id, artifact); err != nil {
		slog.Warn("internal error", "error", err)
		return ErrInternalProcessing
	}

	slog.Info("artifact updated successfully", "id", id)
	return nil
}

func (a ArtifactService) DeleteArtifact(ctx context.Context, id int64) error {
	if err := a.artifactRepo.DeleteArtifact(ctx, id); err != nil {
		slog.Warn("internal error", "error", err)
		return ErrInternalProcessing
	}

	slog.Info("user deleted successfully", "id", id)
	return nil
}

var ErrInternalProcessing = errors.New("internal processing error")
var ErrArtifactNotExists = errors.New("artifact with this id does not exist")
