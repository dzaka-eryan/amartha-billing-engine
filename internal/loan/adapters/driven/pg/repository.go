// File: internal/loan/adapters/secondary/postgres/repository.go
package postgres

import (
	"context"

	"fmt"

	"github.com/dzaka-eryan/amartha-billing-engine/internal/loan/core/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LoanRepository struct {
	db *pgxpool.Pool
}

func NewLoanRepository(db *pgxpool.Pool) *LoanRepository {
	return &LoanRepository{db: db}
}

func (r *LoanRepository) Save(ctx context.Context, loan *domain.Loan) error {
	query := `INSERT INTO loans (id, principal, annual_interest_rate, weeks) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(ctx, query, loan.ID, loan.Principal, loan.AnnualInterestRate, loan.Weeks)
	if err != nil {
		return fmt.Errorf("gagal menyimpan loan ke db: %w", err)
	}
	return nil
}
