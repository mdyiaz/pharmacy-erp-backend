package purchase

type POLine struct {
	ProductID string
	Qty       int
	UnitCost  float64
}

type NewPurchaseOrder struct {
	SupplierID     string
	Reference      string
	DeliveryAddress string
	Note           string
	Lines          []POLine
	Status         string
}

type PurchaseOrder struct {
	ID             string
	SupplierID     string
	Reference      string
	DeliveryAddress string
	Note           string
	Lines          []POLine
	Status         string
}

type GRNLine struct {
	ProductID string
	Qty       int
}

type NewGRN struct {
	POID       string
	SupplierID string
	InvoiceNo  string
	Lines      []GRNLine
}

type GRN struct {
	ID        string
	POID     string
	SupplierID string
	InvoiceNo string
	Lines     []GRNLine
	MatchStatus string
}

type PurchaseReturn struct {
	ID      string
	GRNID   string
	Reason  string
	Reference string
}
