package notifications

type Notification struct {
	ID      string
	Category string
	Type    string
	EntityID string
	Message string
	Level   string
	Status  string
	CreatedAt string
}

type NotificationPreference struct {
	Category string
	Enabled bool
	Channel string
}
