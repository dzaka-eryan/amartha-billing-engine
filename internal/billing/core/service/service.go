// File: internal/billing/core/service/service.go
package service

import (
	"context"

	"fmt"

	"github.com/dzaka-eryan/amartha-billing-engine/internal/billing/core/domain"
	"github.com/dzaka-eryan/amartha-billing-engine/internal/billing/core/ports"
)

type service struct {
	repo ports.ScheduleRepository
}

func New(repo ports.ScheduleRepository) ports.BillingService {
	return &service{repo: repo}
}

func (s *service) CreateScheduleForLoan(ctx context.Context, id string, p, r float64, w int) error {
	schedule, err := domain.NewSchedule(id, p, r, w)
	if err != nil {
		return fmt.Errorf("gagal membuat jadwal baru: %w", err)
	}
	if err := s.repo.Save(ctx, schedule); err != nil {
		return fmt.Errorf("gagal menyimpan jadwal: %w", err)
	}
	fmt.Printf("✅ Jadwal tagihan untuk pinjaman %s berhasil dibuat.\n", id)
	return nil
}
