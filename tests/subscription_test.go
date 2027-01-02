package tests

import (
	"testing"

	"pharmacy-erp-backend/src/modules/subscription"
)

func TestSubscriptionLifecycle(t *testing.T) {
	s := subscription.NewSubscriptionService()
	p, err := s.CreatePlan(subscription.NewPlan{Name: "Basic", Price: 100, Cycle: "monthly"})
	if err != nil {
		t.Fatal(err)
	}
	sub, err := s.Subscribe(p.ID, "PH-1")
	if err != nil {
		t.Fatal(err)
	}
	if sub.Status != "active" {
		t.Fatalf("expected active, got %s", sub.Status)
	}
	s.RunDailyCron()
	rec, err := s.RecordPayment("PAY-1", sub.ID, 100)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Amount != 100 {
		t.Fatalf("expected 100, got %v", rec.Amount)
	}
}
