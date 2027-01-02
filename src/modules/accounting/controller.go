package accounting

import (
	"encoding/json"
	"net/http"
)

type AccountingController struct {
	Service *AccountingService
}

func NewAccountingController(s *AccountingService) *AccountingController {
	return &AccountingController{Service: s}
}

func (c *AccountingController) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var input NewAccount
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	a, err := c.Service.CreateAccount(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a)
}

func (c *AccountingController) CreateJournalEntry(w http.ResponseWriter, r *http.Request) {
	var input NewJournalEntry
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	e, err := c.Service.CreateJournalEntry(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(e)
}

func (c *AccountingController) SetJournalEntryStatus(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	e, err := c.Service.SetDraftStatus(input.ID, input.Status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(e)
}
