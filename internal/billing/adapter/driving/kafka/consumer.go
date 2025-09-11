// File: internal/billing/adapters/primary/kafka/consumer.go
package kafka

import (
	"context"
	"encoding/json"

	"fmt"

	"github.com/dzaka-eryan/amartha-billing-engine/internal/billing/core/ports"
	"github.com/dzaka-eryan/amartha-billing-engine/pkg/eventbus"
	"github.com/segmentio/kafka-go"
)

type LoanEventHandler struct {
	billingService ports.BillingService
	reader         *kafka.Reader
}

func NewLoanEventHandler(svc ports.BillingService, r *kafka.Reader) *LoanEventHandler {
	return &LoanEventHandler{billingService: svc, reader: r}
}

func (h *LoanEventHandler) Run(ctx context.Context) {
	fmt.Println("🎧 Billing consumer mulai mendengarkan event...")
	for {
		msg, err := h.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				break // Context dibatalkan, keluar dari loop
			}
			fmt.Printf("Error saat fetch message: %v\n", err)
			continue
		}

		var event eventbus.LoanCreatedPayload
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			fmt.Printf("Gagal unmarshal message: %v\n", err)
			h.reader.CommitMessages(ctx, msg) // Lewati pesan yang rusak
			continue
		}

		fmt.Printf("📨 Event LoanCreated diterima untuk LoanID: %s\n", event.LoanID)
		err = h.billingService.CreateScheduleForLoan(ctx, event.LoanID, event.Principal, event.AnnualInterestRate, event.Weeks)
		if err != nil {
			fmt.Printf("Gagal memproses event untuk loan %s: %v\n", event.LoanID, err)
		}

		h.reader.CommitMessages(ctx, msg)
	}
	fmt.Println("Billing consumer berhenti.")
}
