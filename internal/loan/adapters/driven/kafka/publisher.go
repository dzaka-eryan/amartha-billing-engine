// File: internal/loan/adapters/secondary/kafka/publisher.go
package kafka

import (
	"context"
	"encoding/json"

	"github.com/dzaka-eryan/amartha-billing-engine/pkg/eventbus"
	"github.com/segmentio/kafka-go"
)

type EventPublisher struct {
	writer *kafka.Writer
}

func NewEventPublisher(writer *kafka.Writer) *EventPublisher {
	return &EventPublisher{writer: writer}
}

func (p *EventPublisher) Publish(ctx context.Context, event eventbus.Event) error {
	payloadBytes, err := json.Marshal(event.Payload())
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Topic: event.Topic(),
		Key:   []byte(event.Key()),
		Value: payloadBytes,
	})
}
