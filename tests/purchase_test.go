package tests

import (
	"testing"

	"pharmacy-erp-backend/src/modules/purchase"
)

func TestPurchaseOrderLifecycle(t *testing.T) {
	s := purchase.NewPurchaseService()
	po, err := s.CreatePurchaseOrder(purchase.NewPurchaseOrder{
		SupplierID: "SUP-1",
		Reference:  "PO-1",
		DeliveryAddress: "Dhaka",
		Lines: []purchase.POLine{{ProductID: "P1", Qty: 5, UnitCost: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if po.Status != "Draft" {
		t.Fatalf("expected Draft, got %s", po.Status)
	}
	if _, err := s.SubmitPurchaseOrder(po.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReceivePurchaseOrder(po.ID); err != nil {
		t.Fatal(err)
	}
	g, err := s.CreateGRN(purchase.NewGRN{POID: po.ID, SupplierID: "SUP-1", InvoiceNo: "INV-1", Lines: []purchase.GRNLine{{ProductID: "P1", Qty: 5}}})
	if err != nil {
		t.Fatal(err)
	}
	if g.MatchStatus != "matched" {
		t.Fatalf("expected matched, got %s", g.MatchStatus)
	}
	r, err := s.CreatePurchaseReturn(purchase.PurchaseReturn{GRNID: g.ID, Reason: "return", Reference: "PRN-1"})
	if err != nil {
		t.Fatal(err)
	}
	if r.ID == "" {
		t.Fatal("expected return ID")
	}
}

func TestCreatePurchaseOrderNoLines(t *testing.T) {
	s := purchase.NewPurchaseService()
	_, err := s.CreatePurchaseOrder(purchase.NewPurchaseOrder{SupplierID: "S1"})
	if err == nil {
		t.Fatal("expected error for no lines")
	}
}
