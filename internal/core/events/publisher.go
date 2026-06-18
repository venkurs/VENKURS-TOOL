// Package events — Kafka/NATS event publishing
// Spec: §1 Kafka + NATS JetStream
package events

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/segmentio/kafka-go"
)

// Publisher sends OSINT events to streaming backends.
type Publisher struct {
	KafkaWriter *kafka.Writer
	NATS        *nats.Conn
}

// NewFromEnv creates publisher from environment.
func NewFromEnv() (*Publisher, error) {
	p := &Publisher{}
	if brokers := os.Getenv("KAFKA_BROKERS"); brokers != "" {
		p.KafkaWriter = &kafka.Writer{
			Addr:     kafka.TCP(brokers),
			Topic:    os.Getenv("KAFKA_TOPIC_EVENTS"),
			Balancer: &kafka.LeastBytes{},
		}
	}
	if natsURL := os.Getenv("NATS_URL"); natsURL != "" {
		nc, err := nats.Connect(natsURL)
		if err == nil {
			p.NATS = nc
		}
	}
	return p, nil
}

// Event represents an OSINT platform event.
type Event struct {
	Type           string         `json:"type"`
	InvestigationID string        `json:"investigation_id,omitempty"`
	Collector      string         `json:"collector,omitempty"`
	Target         string         `json:"target,omitempty"`
	Payload        map[string]any `json:"payload,omitempty"`
	Timestamp      time.Time      `json:"timestamp"`
}

// Publish sends event to Kafka and/or NATS.
func (p *Publisher) Publish(ctx context.Context, ev Event) error {
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}
	data, _ := json.Marshal(ev)

	if p.KafkaWriter != nil {
		if err := p.KafkaWriter.WriteMessages(ctx, kafka.Message{Value: data}); err != nil {
			return fmt.Errorf("kafka: %w", err)
		}
	}
	if p.NATS != nil {
		if err := p.NATS.Publish(os.Getenv("NATS_STREAM")+".events", data); err != nil {
			return fmt.Errorf("nats: %w", err)
		}
	}
	return nil
}

// Close releases connections.
func (p *Publisher) Close() error {
	if p.KafkaWriter != nil {
		_ = p.KafkaWriter.Close()
	}
	if p.NATS != nil {
		p.NATS.Close()
	}
	return nil
}
