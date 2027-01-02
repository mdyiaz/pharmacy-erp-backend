package online

type OTCLine struct {
	ProductID string
	Qty       int
}

type NewOTCOrder struct {
	Items         []OTCLine
	PaymentMethod string
	CustomerID    string
}

type OTCOrder struct {
	ID          string
	Items       []OTCLine
	Status      string
	PaymentMethod string
	CustomerID  string
	CreatedAt   string
}
