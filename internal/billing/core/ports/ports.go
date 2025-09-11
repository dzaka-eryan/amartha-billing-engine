// File: internal/billing/core/ports/ports.go
package ports

import (
	"context"

	"github.com/dzaka-eryan/amartha-billing-engine/internal/billing/core/domain"
)

type ScheduleRepository interface {
	Save(ctx context.Context, schedule *domain.Schedule) error
	Get(ctx context.Context, loanID string) (*domain.Schedule, error)
}

type BillingService interface {
	CreateScheduleForLoan(ctx context.Context, loanID string, principal, rate float64, weeks int) error
}
