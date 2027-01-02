package inventory

type Product struct {
	ID          string
	Name        string
	Generic     string
	DosageForm  string
	Strength    string
	Manufacturer string
	Category    string
	PackSize    string
	MRP         float64
	Barcode     string
	SKU         string
	ColdChain    bool
}

type NewProduct struct {
	Name          string
	Generic       string
	DosageForm    string
	Strength      string
	Manufacturer  string
	Category      string
	PackSize      string
	MRP           float64
	Barcode       string
	SKU           string
	ColdChain     bool
}

type Batch struct {
	ID           string
	ProductID    string
	BatchNo      string
	Expiry       string
	Cost         float64
	Qty          int
	ShelfLocation string
}

type NewBatch struct {
	ProductID    string
	BatchNo      string
	Expiry       string
	Cost         float64
	Qty          int
	ShelfLocation string
}

type StockMovement struct {
	ID       string
	Type     string
	EntityID string
	Qty      int
	Reason   string
	Reference string
	Timestamp string
}

type Alert struct {
	ID       string
	EntityID string
	Type     string
	Status   string
	Note     string
	Resolver string
	Timestamp string
}
