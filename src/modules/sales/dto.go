package sales

type SaleItem struct {
	Barcode string
	Qty     int
	MRP     float64
}

type NewSale struct {
	Items         []SaleItem
	PaymentMethod string
	CustomerID    string
}

type Sale struct {
	ID           string
	Items        []SaleItem
	Total        float64
	PaymentMethod string
	Status       string
	CustomerID   string
}

type Shift struct {
	ID           string
	OpenedAt    string
	CashierPIN  string
	OpeningFloat float64
	ClosedAt    string
	ActualCash  float64
	Discrepancy bool
}
