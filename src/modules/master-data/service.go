package masterdata

import "errors"

type MasterDataService struct {
	Medicines   MedicineRepository
	Customers    CustomerRepository
	Suppliers    SupplierRepository
	ShelfLocations ShelfLocationRepository
	DeviceTokens DeviceTokenRepository
}

func NewMasterDataService() *MasterDataService {
	s := &MasterDataService{
		Medicines:    newMemoryMedicineRepository(),
		Customers:     newMemoryCustomerRepository(),
		Suppliers:     newMemorySupplierRepository(),
		ShelfLocations: newMemoryShelfLocationRepository(),
		DeviceTokens: newMemoryDeviceTokenRepository(),
	}
	s.seedMedicines()
	return s
}

func (s *MasterDataService) seedMedicines() {
	s.Medicines.Create(Medicine{ID: "", Name: "Napa 500mg", Generic: "Naproxen", DosageForm: "Tablet", Strength: "500mg", Manufacturer: "BDDrugBank", Category: "Analgesic", PackSize: "10", MRP: 25, Barcode: "0012345678"})
	s.Medicines.Create(Medicine{ID: "", Name: "Paracetamol", Generic: "Paracetamol", DosageForm: "Tablet", Strength: "500mg", Manufacturer: "BDDrugBank", Category: "Analgesic", PackSize: "10", MRP: 5, Barcode: "0012345679"})
	s.Medicines.Create(Medicine{ID: "", Name: "Vitamin C", Generic: "Ascorbic Acid", DosageForm: "Tablet", Strength: "1000mg", Manufacturer: "BDDrugBank", Category: "Vitamin", PackSize: "30", MRP: 15, Barcode: "0012345680"})
}

func (s *MasterDataService) SearchMedicines(q MedicineSearch) []Medicine {
	return s.Medicines.Search(q)
}

func (s *MasterDataService) AddNewMedicine(input NewMedicine) (Medicine, error) {
	if input.Name == "" {
		return Medicine{}, errors.New("name is required")
	}
	existing := s.Medicines.Search(MedicineSearch{Barcode: input.Barcode})
	if len(existing) > 0 {
		return existing[0], nil
	}
	m := Medicine{
		Name:           input.Name,
		Generic:        input.Generic,
		DosageForm:     input.DosageForm,
		Strength:       input.Strength,
		Manufacturer:   input.Manufacturer,
		Category:       input.Category,
		PackSize:       input.PackSize,
		MRP:            input.MRP,
		Barcode:        input.Barcode,
		RegulatoryFlags: input.RegulatoryFlags,
	}
	return s.Medicines.Create(m), nil
}

func (s *MasterDataService) CreateCustomer(input NewCustomer) (Customer, error) {
	if input.Name == "" {
		return Customer{}, errors.New("name is required")
	}
	c := Customer{
		Name:        input.Name,
		NID:         input.NID,
		Phone:       input.Phone,
		Address:     input.Address,
		DueLimit:    input.DueLimit,
		OpeningDue:  input.OpeningDue,
	}
	return s.Customers.Create(c), nil
}

func (s *MasterDataService) CreateSupplier(input NewSupplier) (Supplier, error) {
	if input.Name == "" {
		return Supplier{}, errors.New("name is required")
	}
	sup := Supplier{
		Name:               input.Name,
		Contact:            input.Contact,
		Phone:              input.Phone,
		Type:               input.Type,
		DrugLicenceExpiry: input.DrugLicenceExpiry,
		PaymentTerms:       input.PaymentTerms,
		Outstanding:        input.Outstanding,
	}
	return s.Suppliers.Create(sup), nil
}

func (s *MasterDataService) CreateShelfLocation(input NewShelfLocation) (ShelfLocation, error) {
	if input.Name == "" {
		return ShelfLocation{}, errors.New("name is required")
	}
	loc := ShelfLocation{
		Name:            input.Name,
		Type:            input.Type,
		TemperatureRange: input.TemperatureRange,
	}
	return s.ShelfLocations.Create(loc), nil
}

func (s *MasterDataService) CreateDeviceToken(input NewDeviceToken) (DeviceToken, error) {
	if input.Token == "" {
		return DeviceToken{}, errors.New("token is required")
	}
	t := DeviceToken{
		Branch:      input.Branch,
		Token:       input.Token,
		Expiry:      input.Expiry,
		BoundDevice: input.BoundDevice,
	}
	return s.DeviceTokens.Create(t), nil
}
