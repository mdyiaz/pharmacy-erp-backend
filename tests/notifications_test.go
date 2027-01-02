package tests

import (
	"testing"

	"pharmacy-erp-backend/src/modules/notifications"
)

func TestNotificationDedupe(t *testing.T) {
	s := notifications.NewNotificationService()
	_, created1, _ := s.Create("Inventory", "low_stock", "P1", "Low stock", "Warning")
	if created1 != true {
		t.Fatal("expected first create")
	}
	_, created2, _ := s.Create("Inventory", "low_stock", "P1", "Low stock", "Warning")
	if created2 != false {
		t.Fatal("expected dedupe")
	}
	ns := s.List("Inventory")
	if len(ns) != 1 {
		t.Fatalf("expected 1, got %d", len(ns))
	}
}

func TestNotificationPreference(t *testing.T) {
	s := notifications.NewNotificationService()
	p := s.GetPreference("Inventory")
	if !p.Enabled {
		t.Fatal("expected enabled")
	}
}
