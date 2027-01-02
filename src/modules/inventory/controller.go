package inventory

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type InventoryController struct {
	Service *InventoryService
}

func NewInventoryController(s *InventoryService) *InventoryController {
	return &InventoryController{Service: s}
}

func (c *InventoryController) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var input NewProduct
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p, err := c.Service.CreateProduct(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (c *InventoryController) AddBatch(w http.ResponseWriter, r *http.Request) {
	var input NewBatch
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	b, err := c.Service.AddBatch(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(b)
}

func (c *InventoryController) AdjustStock(w http.ResponseWriter, r *http.Request) {
	var input struct {
		BatchID  string `json:"batchID"`
		Delta    int    `json:"delta"`
		Reason   string `json:"reason"`
		Reference string `json:"reference"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	m, err := c.Service.AdjustStock(input.BatchID, input.Delta, input.Reason, input.Reference)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func (c *InventoryController) SaleFEFO(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ProductID string `json:"productID"`
		Qty       int    `json:"qty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := c.Service.SaleFEFO(input.ProductID, input.Qty); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (c *InventoryController) ListBatches(w http.ResponseWriter, r *http.Request) {
	productID := r.URL.Query().Get("productID")
	batches := c.Service.ListBatches(productID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(batches)
}

func (c *InventoryController) GetAlerts(w http.ResponseWriter, r *http.Request) {
	alerts := c.Service.GetAlerts()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alerts)
}

func (c *InventoryController) ResolveAlert(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID      string `json:"id"`
		Note    string `json:"note"`
		Resolver string `json:"resolver"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	a, err := c.Service.ResolveAlert(input.ID, input.Note, input.Resolver)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a)
}

func (c *InventoryController) ListMovements(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if v := r.URL.Query().Get("limit"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err != nil || n <= 0 {
			n = 20
		}
		limit = n
	}
	movements := c.Service.ListMovements(limit)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movements)
}
