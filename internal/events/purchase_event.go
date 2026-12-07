// Package events defines the event contracts published to and consumed from Kafka.
package events

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// TopicAntifraudEvents is the Kafka topic for purchase antifraud events.
const TopicAntifraudEvents = "antifraud.events"

// PurchaseEvent represents a purchase event on the antifraud.events topic.
type PurchaseEvent struct {
	PurchaseID uuid.UUID `json:"purchase_id"`
	CustomerID uuid.UUID `json:"customer_id"`
	MerchantID uuid.UUID `json:"merchant_id"`
	Timestamp  time.Time `json:"timestamp"`
}

// Validate checks that all required fields are present and non-zero.
func (e PurchaseEvent) Validate() error {
	if e.PurchaseID == uuid.Nil {
		return errors.New("purchase_id is required")
	}
	if e.CustomerID == uuid.Nil {
		return errors.New("customer_id is required")
	}
	if e.MerchantID == uuid.Nil {
		return errors.New("merchant_id is required")
	}
	if e.Timestamp.IsZero() {
		return errors.New("timestamp is required")
	}
	return nil
}

// DecodePurchaseEvent unmarshals JSON bytes into a PurchaseEvent and validates it.
func DecodePurchaseEvent(data []byte) (PurchaseEvent, error) {
	var event PurchaseEvent
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&event); err != nil {
		return PurchaseEvent{}, fmt.Errorf("decode purchase event: %w", err)
	}
	if err := event.Validate(); err != nil {
		return PurchaseEvent{}, err
	}
	return event, nil
}
