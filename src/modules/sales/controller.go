package sales

import (
	"encoding/json"
	"net/http"
)

type SalesController struct {
	Service *SalesService
}

func NewSalesController(s *SalesService) *SalesController {
	return &SalesController{Service: s}
}

func (c *SalesController) CreateSale(w http.ResponseWriter, r *http.Request) {
	var input NewSale
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sale, err := c.Service.CreateSale(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sale)
}

func (c *SalesController) CreateShift(w http.ResponseWriter, r *http.Request) {
	var input Shift
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sh, err := c.Service.CreateShift(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sh)
}

func (c *SalesController) CloseShift(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ShiftID  string  `json:"shiftID"`
		ActualCash float64 `json:"actualCash"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sh, err := c.Service.CloseShift(input.ShiftID, input.ActualCash)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sh)
}

func (c *SalesController) Due(w http.ResponseWriter, r *http.Request) {
	customerID := r.URL.Query().Get("customerID")
	due := c.Service.DueFor(customerID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(due)
}
