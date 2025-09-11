// File: internal/billing/adapters/secondary/postgres/repository.go
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dzaka-eryan/amartha-billing-engine/internal/billing/core/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ScheduleRepository struct {
	db *pgxpool.Pool
}

func NewScheduleRepository(db *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) Save(ctx context.Context, s *domain.Schedule) error {
	installmentsJSON, err := json.Marshal(s.Installments)
	if err != nil {
		return fmt.Errorf("gagal marshal installments: %w", err)
	}
	query := `INSERT INTO billing_schedules (loan_id, total_amount, weekly_payment, installments)
			   VALUES ($1, $2, $3, $4) ON CONFLICT (loan_id) DO UPDATE SET
			   total_amount = EXCLUDED.total_amount, weekly_payment = EXCLUDED.weekly_payment,
			   installments = EXCLUDED.installments, updated_at = NOW()`
	_, err = r.db.Exec(ctx, query, s.LoanID, s.TotalAmount, s.WeeklyPayment, installmentsJSON)
	if err != nil {
		return fmt.Errorf("gagal menyimpan schedule ke db: %w", err)
	}
	return nil
}

func (r *ScheduleRepository) Get(ctx context.Context, loanID string) (*domain.Schedule, error) {
	// Implementasi Get jika dibutuhkan
	return nil, fmt.Errorf("belum diimplementasi")
}
