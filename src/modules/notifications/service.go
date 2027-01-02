package notifications

import (
	"time"
)

type NotificationService struct {
	Repo  NotificationRepository
	Prefs NotificationPreferenceRepository
}

func NewNotificationService() *NotificationService {
	s := &NotificationService{
		Repo:  newMemoryNotificationRepository(),
		Prefs: newMemoryNotificationPreferenceRepository(),
	}
	s.Prefs.Set("Inventory", true, "in-app")
	s.Prefs.Set("Master Data", true, "in-app")
	s.Prefs.Set("Sales", true, "in-app")
	s.Prefs.Set("Purchases", true, "in-app")
	s.Prefs.Set("Compliance", true, "in-app")
	s.Prefs.Set("POS", true, "in-app")
	s.Prefs.Set("General", true, "in-app")
	s.Prefs.Set("Setup", true, "in-app")
	s.Prefs.Set("System", true, "in-app")
	return s
}

func (s *NotificationService) Create(category, ntype, entityID, message, level string) (Notification, bool, error) {
	n := Notification{
		Category: category,
		Type:     ntype,
		EntityID: entityID,
		Message:  message,
		Level:    level,
		Status:   "Unread",
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	n, created := s.Repo.Create(n)
	return n, created, nil
}

func (s *NotificationService) List(category string) []Notification {
	return s.Repo.List(category)
}

func (s *NotificationService) MarkAllRead() error {
	return s.Repo.MarkAllRead()
}

func (s *NotificationService) GetPreference(category string) NotificationPreference {
	return s.Prefs.Get(category)
}

func (s *NotificationService) SetPreference(category string, enabled bool, channel string) {
	s.Prefs.Set(category, enabled, channel)
}
