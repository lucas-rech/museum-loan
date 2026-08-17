package models

import "time"

type Artifact struct {
	ID          int64
	Register    string
	Name        string
	Description string
	Category    ArtifactCategory
	Status      ArtifactStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Deleted     bool
}

type ArtifactStatus string
type ArtifactCategory string

const (
	StatusAvailable    ArtifactStatus = "DISPONIVEL"
	StatusBorrowed     ArtifactStatus = "EMPRESTADO"
	StatusInExhibition ArtifactStatus = "EM_EXIBICAO"
	StatusRestoration  ArtifactStatus = "RESTAURACAO"
)

const (
	CategorySculpture ArtifactCategory = "ESCULTURA"
	CategoryPainting  ArtifactCategory = "PINTURA"
	CategoryFossil    ArtifactCategory = "FOSSIL"
	CategoryTextile   ArtifactCategory = "TEXTIL"
)
