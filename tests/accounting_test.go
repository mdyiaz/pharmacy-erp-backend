package tests

import (
	"testing"

	"pharmacy-erp-backend/src/modules/accounting"
)

func TestAccountingCreateAccountAndEntry(t *testing.T) {
	s := accounting.NewAccountingService()
	a, err := s.CreateAccount(accounting.NewAccount{Code: "2000", Name: "Accounts Payable", Class: "Liability", NormalSide: "Cr"})
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == "" {
		t.Fatal("expected account ID")
	}
	e, err := s.CreateJournalEntry(accounting.NewJournalEntry{VoucherNo: "JV-1", Type: "JV", Lines: []accounting.JournalLine{{AccountID: a.ID, Cr: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	if e.Status != "posted" {
		t.Fatalf("expected auto-posted, got %s", e.Status)
	}
	e2, err := s.SetDraftStatus(e.ID, "draft")
	if err != nil {
		t.Fatal(err)
	}
	if e2.Status != "draft" {
		t.Fatalf("expected draft, got %s", e2.Status)
	}
}
