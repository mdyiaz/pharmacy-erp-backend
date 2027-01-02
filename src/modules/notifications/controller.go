package notifications

import (
	"encoding/json"
	"net/http"
)

type NotificationsController struct {
	Service *NotificationService
}

func NewNotificationsController(s *NotificationService) *NotificationsController {
	return &NotificationsController{Service: s}
}

func (c *NotificationsController) Create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Category  string `json:"category"`
		Type      string `json:"type"`
		EntityID  string `json:"entityId"`
		Message   string `json:"message"`
		Level     string `json:"level"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	n, _, err := c.Service.Create(input.Category, input.Type, input.EntityID, input.Message, input.Level)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(n)
}

func (c *NotificationsController) List(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	ns := c.Service.List(category)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ns)
}

func (c *NotificationsController) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	if err := c.Service.MarkAllRead(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (c *NotificationsController) GetPreference(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	p := c.Service.GetPreference(category)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (c *NotificationsController) SetPreference(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Category string `json:"category"`
		Enabled  bool   `json:"enabled"`
		Channel  string `json:"channel"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	c.Service.SetPreference(input.Category, input.Enabled, input.Channel)
	w.WriteHeader(http.StatusOK)
}
