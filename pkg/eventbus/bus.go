// File: pkg/eventbus/bus.go
package eventbus

import (
	"time"

	"github.com/segmentio/kafka-go"
)

const LoanCreatedTopic = "loan_created"

// Event adalah interface generik untuk semua event dalam sistem.
type Event interface {
	Topic() string
	Key() string
	Payload() interface{}
}

// LoanCreatedPayload adalah data untuk event LoanCreated.
type LoanCreatedPayload struct {
	LoanID             string  `json:"loan_id"`
	Principal          float64 `json:"principal"`
	AnnualInterestRate float64 `json:"annual_interest_rate"`
	Weeks              int     `json:"weeks"`
}

type loanCreatedEvent struct {
	payload LoanCreatedPayload
}

func NewLoanCreatedEvent(id string, principal, rate float64, weeks int) Event {
	return &loanCreatedEvent{
		payload: LoanCreatedPayload{
			LoanID:             id,
			Principal:          principal,
			AnnualInterestRate: rate,
			Weeks:              weeks,
		},
	}
}
func (e *loanCreatedEvent) Topic() string        { return LoanCreatedTopic }
func (e *loanCreatedEvent) Key() string          { return e.payload.LoanID }
func (e *loanCreatedEvent) Payload() interface{} { return e.payload }

// --- Kafka Helpers ---
func NewKafkaWriter(brokers []string) *kafka.Writer {
	return &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Balancer: &kafka.LeastBytes{},
	}
}

func NewKafkaReader(brokers []string, topic string, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		GroupID:        groupID,
		Topic:          topic,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
	})
}
