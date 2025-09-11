// File: internal/loan/core/service/service.go
package service

import (
	"context"
	"fmt"

	"github.com/dzaka-eryan/amartha-billing-engine/internal/loan/core/domain"
	"github.com/dzaka-eryan/amartha-billing-engine/internal/loan/core/ports"
	"github.com/dzaka-eryan/amartha-billing-engine/pkg/eventbus"
)

type service struct {
	repo      ports.LoanRepository
	publisher ports.EventPublisher
}

func New(repo ports.LoanRepository, publisher ports.EventPublisher) ports.LoanService {
	return &service{repo: repo, publisher: publisher}
}

func (s *service) CreateNewLoan(ctx context.Context, principal, rate float64, weeks int) (*domain.Loan, error) {
	loan := domain.NewLoan(principal, rate, weeks)

	if err := s.repo.Save(ctx, loan); err != nil {
		return nil, fmt.Errorf("gagal menyimpan pinjaman: %w", err)
	}

	event := eventbus.NewLoanCreatedEvent(loan.ID, loan.Principal, loan.AnnualInterestRate, loan.Weeks)
	if err := s.publisher.Publish(ctx, event); err != nil {
		return nil, fmt.Errorf("gagal mempublikasikan event: %w", err)
	}
	fmt.Printf("✅ Pinjaman %s dibuat dan event dipublikasikan.\n", loan.ID)
	return loan, nil
}
