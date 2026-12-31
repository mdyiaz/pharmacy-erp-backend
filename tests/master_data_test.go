package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pharmacy-erp-backend/src/modules/master-data"
)

func TestSearchMedicinesByBarcode(t *testing.T) {
	s := masterdata.NewMasterDataService()
	res := s.SearchMedicines(masterdata.MedicineSearch{Barcode: "0012345678"})
	if len(res) != 1 {
		t.Fatalf("expected 1 result, got %d", len(res))
	}
}

func TestSearchMedicinesByName(t *testing.T) {
	s := masterdata.NewMasterDataService()
	res := s.SearchMedicines(masterdata.MedicineSearch{Name: "Napa"})
	if len(res) != 1 {
		t.Fatalf("expected 1 result, got %d", len(res))
	}
}

func TestAddNewMedicineCreatesNew(t *testing.T) {
	s := masterdata.NewMasterDataService()
	input := masterdata.NewMedicine{Name: "New Med", Generic: "G", DosageForm: "Tablet", Strength: "10mg", Manufacturer: "X", Category: "C", PackSize: "1", MRP: 1, Barcode: "999"}
	m, err := s.AddNewMedicine(input)
	if err != nil {
		t.Fatal(err)
	}
	if m.ID == "" {
		t.Fatal("expected ID to be set")
	}
}

func TestAddNewMedicineReturnsExisting(t *testing.T) {
	s := masterdata.NewMasterDataService()
	input := masterdata.NewMedicine{Name: "Napa 500mg", Generic: "Naproxen", DosageForm: "Tablet", Strength: "500mg", Manufacturer: "BDDrugBank", Category: "Analgesic", PackSize: "10", MRP: 25, Barcode: "0012345678"}
	m, err := s.AddNewMedicine(input)
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "Napa 500mg" {
		t.Fatalf("expected existing medicine, got %s", m.Name)
	}
}

func TestAddNewMedicineHandler(t *testing.T) {
	s := masterdata.NewMasterDataService()
	c := masterdata.NewMasterDataController(s)
	body := `{"name":"Test Med","generic":"TG","dosageForm":"Tablet","strength":"10mg","manufacturer":"X","category":"C","packSize":"1","mrp":1,"barcode":"999"}`
	req := httptest.NewRequest("POST", "/medicines/add-new", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c.AddNewMedicine(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var m masterdata.Medicine
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m.Name != "Test Med" {
		t.Fatalf("expected Test Med, got %s", m.Name)
	}
}
