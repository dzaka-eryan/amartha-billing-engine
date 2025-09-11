// File: internal/billing/core/domain/schedule.go
package domain

import "fmt"

type InstallmentStatus string

const (
	StatusPending InstallmentStatus = "PENDING"
	StatusPaid    InstallmentStatus = "PAID"
)

type Installment struct {
	WeekNumber int               `json:"week_number"`
	Amount     float64           `json:"amount"`
	Status     InstallmentStatus `json:"status"`
}

type Schedule struct {
	LoanID        string         `json:"loan_id"`
	TotalAmount   float64        `json:"total_amount"`
	WeeklyPayment float64        `json:"weekly_payment"`
	Installments  []*Installment `json:"installments"`
}

func NewSchedule(loanID string, principal, rate float64, weeks int) (*Schedule, error) {
	if weeks <= 0 {
		return nil, fmt.Errorf("minggu harus angka positif")
	}
	totalAmount := principal * (1 + rate)
	weeklyPayment := totalAmount / float64(weeks)
	installments := make([]*Installment, weeks)
	for i := 0; i < weeks; i++ {
		installments[i] = &Installment{
			WeekNumber: i + 1,
			Amount:     weeklyPayment,
			Status:     StatusPending,
		}
	}
	return &Schedule{
		LoanID:        loanID,
		TotalAmount:   totalAmount,
		WeeklyPayment: weeklyPayment,
		Installments:  installments,
	}, nil
}
