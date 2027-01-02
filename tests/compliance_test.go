package tests

import (
	"testing"

	"pharmacy-erp-backend/src/modules/compliance"
)

func TestComplianceCreate(t *testing.T) {
	s := compliance.NewComplianceService()
	l, err := s.CreateLicence(compliance.Licence{BranchID: "BR-1", Type: "Retail", Number: "LIC-1", Issue: "2026-01-01", Expiry: "2027-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	log, err := s.CreateControlledDrugLog(compliance.ControlledDrugLog{DrugName: "Morphine", Date: "2026-01-01", TwoPersonVerify: true, WitnessPIN: "1234", DailyReconciliation: true, BM27: false})
	if err != nil {
		t.Fatal(err)
	}
	if l.ID == "" || log.ID == "" {
		t.Fatal("expected IDs")
	}
}
