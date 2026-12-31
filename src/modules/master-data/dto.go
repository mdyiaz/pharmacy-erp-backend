package masterdata

type MedicineSearch struct {
	Name        string
	Generic     string
	Barcode     string
	Manufacturer string
}

type Medicine struct {
	ID             string
	Name           string
	Generic        string
	DosageForm     string
	Strength       string
	Manufacturer   string
	Category       string
	PackSize       string
	MRP            float64
	Barcode        string
	SKU            string
	RegulatoryFlags []string
}

type NewMedicine struct {
	Name           string
	Generic        string
	DosageForm     string
	Strength       string
	Manufacturer   string
	Category       string
	PackSize       string
	MRP            float64
	Barcode        string
	RegulatoryFlags []string
}

type Customer struct {
	ID          string
	Name        string
	NID         string
	Phone       string
	Address     string
	DueLimit    float64
	OpeningDue  float64
}

type NewCustomer struct {
	Name      string
	NID       string
	Phone     string
	Address   string
	DueLimit  float64
	OpeningDue float64
}

type Supplier struct {
	ID                string
	Name              string
	Contact           string
	Phone             string
	Type              string
	DrugLicenceExpiry string
	PaymentTerms      string
	Outstanding       float64
}

type NewSupplier struct {
	Name               string
	Contact            string
	Phone              string
	Type               string
	DrugLicenceExpiry string
	PaymentTerms       string
	Outstanding        float64
}

type ShelfLocation struct {
	ID              string
	Name            string
	Type            string
	TemperatureRange string
}

type NewShelfLocation struct {
	Name            string
	Type            string
	TemperatureRange string
}

type DeviceToken struct {
	ID          string
	Branch      string
	Token       string
	Expiry      string
	BoundDevice string
	Status      string
}

type NewDeviceToken struct {
	Branch      string
	Token       string
	Expiry      string
	BoundDevice string
}
