package notifications

import (
	"fmt"
)

type NotificationRepository interface {
	Create(n Notification) (Notification, bool)
	List(category string) []Notification
	MarkAllRead() error
}

type NotificationPreferenceRepository interface {
	Get(category string) NotificationPreference
	Set(category string, enabled bool, channel string)
}

type memoryNotificationRepository struct {
	items []Notification
}

func (r *memoryNotificationRepository) Create(n Notification) (Notification, bool) {
	for _, existing := range r.items {
		if existing.Type == n.Type && existing.EntityID == n.EntityID && existing.Level == n.Level && sameDate(existing.CreatedAt, n.CreatedAt) {
			return existing, false
		}
	}
	n.ID = fmt.Sprintf("NTF-%04d", len(r.items)+1)
	r.items = append(r.items, n)
	return n, true
}

func sameDate(a, b string) bool {
	return a[:10] == b[:10]
}

func (r *memoryNotificationRepository) List(category string) []Notification {
	var out []Notification
	for _, n := range r.items {
		if category == "" || n.Category == category {
			out = append(out, n)
		}
	}
	return out
}

func (r *memoryNotificationRepository) MarkAllRead() error {
	for i := range r.items {
		r.items[i].Status = "Read"
	}
	return nil
}

type memoryNotificationPreferenceRepository struct {
	items map[string]NotificationPreference
}

func (r *memoryNotificationPreferenceRepository) Get(category string) NotificationPreference {
	return r.items[category]
}

func (r *memoryNotificationPreferenceRepository) Set(category string, enabled bool, channel string) {
	r.items[category] = NotificationPreference{Category: category, Enabled: enabled, Channel: channel}
}

func newMemoryNotificationRepository() NotificationRepository { return &memoryNotificationRepository{} }
func newMemoryNotificationPreferenceRepository() NotificationPreferenceRepository {
	m := map[string]NotificationPreference{}
	return &memoryNotificationPreferenceRepository{items: m}
}
