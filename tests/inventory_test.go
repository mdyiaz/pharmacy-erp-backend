package tests

import (
	"testing"

	"pharmacy-erp-backend/src/modules/inventory"
)

func TestInventoryFlow(t *testing.T) {
	s := inventory.NewInventoryService()
	p, err := s.CreateProduct(inventory.NewProduct{Name: "Test Med", Generic: "G", DosageForm: "Tablet", Strength: "10mg", Manufacturer: "M", Category: "C", PackSize: "1", MRP: 1, Barcode: "B1", SKU: "SKU1"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.AddBatch(inventory.NewBatch{ProductID: p.ID, BatchNo: "BN1", Expiry: "12/2099", Cost: 2, Qty: 10, ShelfLocation: "A1"})
	if err != nil {
		t.Fatal(err)
	}
	if b.ID == "" {
		t.Fatal("expected batch ID")
	}
	m, err := s.AdjustStock(b.ID, 5, "found", "REF-1")
	if err != nil {
		t.Fatal(err)
	}
	if m.Qty != 5 {
		t.Fatalf("expected delta 5, got %d", m.Qty)
	}
	if err := s.SaleFEFO(p.ID, 4); err != nil {
		t.Fatal(err)
	}
	batches := s.ListBatches(p.ID)
	if len(batches) != 1 || batches[0].Qty != 11 {
		t.Fatalf("expected qty 11, got %+v", batches)
	}
	alerts := s.GetAlerts()
	if len(alerts) != 0 {
		t.Fatalf("expected no alerts for safe expiry, got %+v", alerts)
	}
	if _, err := s.AddBatch(inventory.NewBatch{ProductID: p.ID, BatchNo: "BN2", Expiry: "01/2000", Cost: 1, Qty: 1, ShelfLocation: "A1"}); err != nil {
		t.Fatal(err)
	}
	alerts = s.GetAlerts()
	if len(alerts) != 1 || alerts[0].Type != "Critical" {
		t.Fatalf("expected 1 Critical alert, got %+v", alerts)
	}
	resolved, err := s.ResolveAlert(alerts[0].ID, "ok", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != "Resolved" {
		t.Fatalf("expected Resolved, got %s", resolved.Status)
	}
}
