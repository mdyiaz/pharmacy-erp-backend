package tests

import (
	"testing"

	"pharmacy-erp-backend/src/modules/online"
)

func TestOnlineOTCStatusFlow(t *testing.T) {
	s := online.NewOnlineOTCService()
	o, err := s.CreateOTCOrder(online.NewOTCOrder{Items: []online.OTCLine{{ProductID: "P1", Qty: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "pending" {
		t.Fatalf("expected pending, got %s", o.Status)
	}
	o, err = s.ConfirmOrder(o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "confirmed" {
		t.Fatalf("expected confirmed, got %s", o.Status)
	}
	o, err = s.MarkReady(o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "ready" {
		t.Fatalf("expected ready, got %s", o.Status)
	}
	o, err = s.CompleteOrder(o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "completed" {
		t.Fatalf("expected completed, got %s", o.Status)
	}
	o2, err := s.CancelOrder(o.ID)
	if err == nil {
		t.Fatal("expected error cancelling completed")
	}
	_ = o2
}

func TestOnlineOTCCancel(t *testing.T) {
	s := online.NewOnlineOTCService()
	o, err := s.CreateOTCOrder(online.NewOTCOrder{Items: []online.OTCLine{{ProductID: "P1", Qty: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	o, err = s.CancelOrder(o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "cancelled" {
		t.Fatalf("expected cancelled, got %s", o.Status)
	}
}
