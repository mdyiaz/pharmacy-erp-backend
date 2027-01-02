package purchase

import (
	"encoding/json"
	"net/http"
)

type PurchaseController struct {
	Service *PurchaseService
}

func NewPurchaseController(s *PurchaseService) *PurchaseController {
	return &PurchaseController{Service: s}
}

func (c *PurchaseController) CreatePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	var input NewPurchaseOrder
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	po, err := c.Service.CreatePurchaseOrder(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(po)
}

func (c *PurchaseController) SubmitPurchaseOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	po, err := c.Service.SubmitPurchaseOrder(input.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(po)
}

func (c *PurchaseController) ReceivePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	po, err := c.Service.ReceivePurchaseOrder(input.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(po)
}

func (c *PurchaseController) CancelPurchaseOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	po, err := c.Service.CancelPurchaseOrder(input.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(po)
}

func (c *PurchaseController) CreateGRN(w http.ResponseWriter, r *http.Request) {
	var input NewGRN
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	g, err := c.Service.CreateGRN(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g)
}

func (c *PurchaseController) CreatePurchaseReturn(w http.ResponseWriter, r *http.Request) {
	var input PurchaseReturn
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	pr, err := c.Service.CreatePurchaseReturn(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pr)
}
