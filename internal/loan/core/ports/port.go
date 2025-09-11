// File: internal/loan/core/ports/ports.go
package ports

import (
	"context"

	"github.com/dzaka-eryan/amartha-billing-engine/internal/loan/core/domain"
	"github.com/dzaka-eryan/amartha-billing-engine/pkg/eventbus"
)

type LoanRepository interface {
	Save(ctx context.Context, loan *domain.Loan) error
}

type EventPublisher interface {
	Publish(ctx context.Context, event eventbus.Event) error
}

type LoanService interface {
	CreateNewLoan(ctx context.Context, principal, annualInterestRate float64, weeks int) (*domain.Loan, error)
}
