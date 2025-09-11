// File: internal/loan/core/domain/loan.go
package domain

import "github.com/google/uuid"

type Loan struct {
	ID                 string
	Principal          float64
	AnnualInterestRate float64
	Weeks              int
}

func NewLoan(principal, annualInterestRate float64, weeks int) *Loan {
	return &Loan{
		ID:                 uuid.NewString(),
		Principal:          principal,
		AnnualInterestRate: annualInterestRate,
		Weeks:              weeks,
	}
}
