package tests

import (
	"testing"

	"pharmacy-erp-backend/src/modules/sales"
)

func TestCreateSaleWithDue(t *testing.T) {
	s := sales.NewSalesService()
	input := sales.NewSale{
		Items:         []sales.SaleItem{{Barcode: "B1", Qty: 2, MRP: 10}},
		PaymentMethod: "due",
		CustomerID:    "C1",
	}
	sale, err := s.CreateSale(input)
	if err != nil {
		t.Fatal(err)
	}
	if sale.Total != 20 {
		t.Fatalf("expected total 20, got %v", sale.Total)
	}
	if s.DueFor("C1") != 20 {
		t.Fatalf("expected due 20, got %v", s.DueFor("C1"))
	}
	collected, err := s.CollectDue("C1")
	if err != nil || collected != 20 {
		t.Fatalf("expected collected 20, got %v err %v", collected, err)
	}
}

func TestCreateShiftInvalidPIN(t *testing.T) {
	s := sales.NewSalesService()
	_, err := s.CreateShift(sales.Shift{CashierPIN: "123"})
	if err == nil {
		t.Fatal("expected error for short PIN")
	}
	sh, err := s.CreateShift(sales.Shift{CashierPIN: "1234", OpeningFloat: 100})
	if err != nil {
		t.Fatal(err)
	}
	if sh.ID == "" {
		t.Fatal("expected shift ID")
	}
	sh, err = s.CloseShift(sh.ID, 100)
	if err != nil {
		t.Fatal(err)
	}
	if sh.Discrepancy {
		t.Fatal("expected no discrepancy")
	}
}
