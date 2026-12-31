package masterdata

import (
	"fmt"
	"strings"
)

type MedicineRepository interface {
	Search(q MedicineSearch) []Medicine
	Create(m Medicine) Medicine
}

type CustomerRepository interface {
	Create(c Customer) Customer
	List() []Customer
}

type SupplierRepository interface {
	Create(s Supplier) Supplier
	List() []Supplier
}

type ShelfLocationRepository interface {
	Create(l ShelfLocation) ShelfLocation
	List() []ShelfLocation
}

type DeviceTokenRepository interface {
	Create(t DeviceToken) DeviceToken
}

type memoryMedicineRepository struct {
	items []Medicine
}

func (r *memoryMedicineRepository) Search(q MedicineSearch) []Medicine {
	var out []Medicine
	for _, m := range r.items {
		if q.Name != "" && !strings.Contains(strings.ToLower(m.Name), strings.ToLower(q.Name)) {
			continue
		}
		if q.Generic != "" && !strings.Contains(strings.ToLower(m.Generic), strings.ToLower(q.Generic)) {
			continue
		}
		if q.Barcode != "" && m.Barcode != q.Barcode {
			continue
		}
		if q.Manufacturer != "" && !strings.Contains(strings.ToLower(m.Manufacturer), strings.ToLower(q.Manufacturer)) {
			continue
		}
		out = append(out, m)
	}
	return out
}

func (r *memoryMedicineRepository) Create(m Medicine) Medicine {
	m.ID = fmt.Sprintf("MED-%04d", len(r.items)+1)
	r.items = append(r.items, m)
	return m
}

type memoryCustomerRepository struct {
	items []Customer
}

func (r *memoryCustomerRepository) Create(c Customer) Customer {
	c.ID = fmt.Sprintf("CUS-%04d", len(r.items)+1)
	r.items = append(r.items, c)
	return c
}

func (r *memoryCustomerRepository) List() []Customer {
	return r.items
}

type memorySupplierRepository struct {
	items []Supplier
}

func (r *memorySupplierRepository) Create(s Supplier) Supplier {
	s.ID = fmt.Sprintf("SUP-%04d", len(r.items)+1)
	r.items = append(r.items, s)
	return s
}

func (r *memorySupplierRepository) List() []Supplier {
	return r.items
}

type memoryShelfLocationRepository struct {
	items []ShelfLocation
}

func (r *memoryShelfLocationRepository) Create(l ShelfLocation) ShelfLocation {
	l.ID = fmt.Sprintf("LOC-%04d", len(r.items)+1)
	r.items = append(r.items, l)
	return l
}

func (r *memoryShelfLocationRepository) List() []ShelfLocation {
	return r.items
}

type memoryDeviceTokenRepository struct {
	items []DeviceToken
}

func (r *memoryDeviceTokenRepository) Create(t DeviceToken) DeviceToken {
	t.ID = fmt.Sprintf("DEV-%04d", len(r.items)+1)
	r.items = append(r.items, t)
	return t
}

func newMemoryMedicineRepository() MedicineRepository { return &memoryMedicineRepository{} }
func newMemoryCustomerRepository() CustomerRepository { return &memoryCustomerRepository{} }
func newMemorySupplierRepository() SupplierRepository { return &memorySupplierRepository{} }
func newMemoryShelfLocationRepository() ShelfLocationRepository { return &memoryShelfLocationRepository{} }
func newMemoryDeviceTokenRepository() DeviceTokenRepository { return &memoryDeviceTokenRepository{} }
