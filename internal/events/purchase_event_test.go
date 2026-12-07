package events

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDecodePurchaseEvent(t *testing.T) {
	validJSON := []byte(`{
		"purchase_id": "11111111-1111-4111-8111-111111111111",
		"customer_id": "22222222-2222-4222-8222-222222222222",
		"merchant_id": "33333333-3333-4333-8333-333333333333",
		"timestamp": "2026-12-07T03:00:00Z"
	}`)

	ev, err := DecodePurchaseEvent(validJSON)
	if err != nil {
		t.Fatalf("expected valid event, got error: %v", err)
	}
	if ev.PurchaseID != uuid.MustParse("11111111-1111-4111-8111-111111111111") {
		t.Fatalf("unexpected purchase_id: %s", ev.PurchaseID)
	}
	if !ev.Timestamp.Equal(time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected timestamp: %v", ev.Timestamp)
	}

	cases := []struct {
		name string
		raw  string
	}{
		{
			name: "invalid uuid",
			raw:  `{"purchase_id":"not-a-uuid","customer_id":"22222222-2222-4222-8222-222222222222","merchant_id":"33333333-3333-4333-8333-333333333333","timestamp":"2026-12-07T03:00:00Z"}`,
		},
		{
			name: "missing uuid",
			raw:  `{"customer_id":"22222222-2222-4222-8222-222222222222","merchant_id":"33333333-3333-4333-8333-333333333333","timestamp":"2026-12-07T03:00:00Z"}`,
		},
		{
			name: "missing timestamp",
			raw:  `{"purchase_id":"11111111-1111-4111-8111-111111111111","customer_id":"22222222-2222-4222-8222-222222222222","merchant_id":"33333333-3333-4333-8333-333333333333"}`,
		},
		{
			name: "unknown field",
			raw:  `{"purchase_id":"11111111-1111-4111-8111-111111111111","customer_id":"22222222-2222-4222-8222-222222222222","merchant_id":"33333333-3333-4333-8333-333333333333","timestamp":"2026-12-07T03:00:00Z","extra":1}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodePurchaseEvent([]byte(tc.raw)); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
