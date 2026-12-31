package masterdata

import (
	"encoding/json"
	"net/http"
)

type MasterDataController struct {
	Service *MasterDataService
}

func NewMasterDataController(s *MasterDataService) *MasterDataController {
	return &MasterDataController{Service: s}
}

func (c *MasterDataController) SearchMedicines(w http.ResponseWriter, r *http.Request) {
	q := MedicineSearch{}
	q.Name = r.URL.Query().Get("name")
	q.Generic = r.URL.Query().Get("generic")
	q.Barcode = r.URL.Query().Get("barcode")
	q.Manufacturer = r.URL.Query().Get("manufacturer")
	result := c.Service.SearchMedicines(q)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (c *MasterDataController) AddNewMedicine(w http.ResponseWriter, r *http.Request) {
	var input NewMedicine
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	m, err := c.Service.AddNewMedicine(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func (c *MasterDataController) ListCustomers(w http.ResponseWriter, r *http.Request) {
	customers := c.Service.Customers.List()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customers)
}

func (c *MasterDataController) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var input NewCustomer
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	cust, err := c.Service.CreateCustomer(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cust)
}

func (c *MasterDataController) ListSuppliers(w http.ResponseWriter, r *http.Request) {
	suppliers := c.Service.Suppliers.List()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(suppliers)
}

func (c *MasterDataController) CreateSupplier(w http.ResponseWriter, r *http.Request) {
	var input NewSupplier
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sup, err := c.Service.CreateSupplier(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sup)
}

func (c *MasterDataController) ListShelfLocations(w http.ResponseWriter, r *http.Request) {
	locs := c.Service.ShelfLocations.List()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(locs)
}

func (c *MasterDataController) CreateShelfLocation(w http.ResponseWriter, r *http.Request) {
	var input NewShelfLocation
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	loc, err := c.Service.CreateShelfLocation(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(loc)
}
