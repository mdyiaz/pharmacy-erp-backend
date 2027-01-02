package setup

import (
	"encoding/json"
	"net/http"
)

type SetupController struct {
	Service *SetupService
}

func NewSetupController(s *SetupService) *SetupController {
	return &SetupController{Service: s}
}

func (c *SetupController) CreateBranch(w http.ResponseWriter, r *http.Request) {
	var input Branch
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	b, err := c.Service.CreateBranch(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(b)
}

func (c *SetupController) CreateRole(w http.ResponseWriter, r *http.Request) {
	var input Role
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	role, err := c.Service.CreateRole(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(role)
}

func (c *SetupController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input User
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	u, err := c.Service.CreateUser(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}

func (c *SetupController) SetSetting(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	c.Service.SetSetting(input.Key, input.Value)
	w.WriteHeader(http.StatusOK)
}

func (c *SetupController) GetSetting(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c.Service.GetSetting(key))
}
