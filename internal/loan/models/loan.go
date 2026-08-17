package models

import "time"

type Loan struct {
	ID         int64      `json:"id"`
	ArtifactID int64      `json:"artifactId"`
	UserID     int64      `json:"userId"`
	BorrowedAt time.Time  `json:"borrowedAt"`
	ReturnedAt time.Time  `json:"returnedAt"`
	Status     LoanStatus `json:"status"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

type LoanStatus string

const (
	StatusAvailable LoanStatus = "PENDENTE"
	StatusBorrowed  LoanStatus = "FINALZIADO"
)
