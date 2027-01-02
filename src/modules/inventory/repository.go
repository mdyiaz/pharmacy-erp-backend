package inventory

import (
	"fmt"
	"time"
)

type ProductRepository interface {
	Create(p Product) Product
	Get(id string) (Product, bool)
}

type BatchRepository interface {
	Create(b Batch) Batch
	List(productID string) []Batch
	Get(id string) (Batch, bool)
	Update(b Batch) error
}

type StockMovementRepository interface {
	Create(m StockMovement) StockMovement
	List(limit int) []StockMovement
}

type AlertRepository interface {
	Create(a Alert) Alert
	List() []Alert
	UpdateStatus(id, note, resolver string) (Alert, error)
}

type memoryProductRepository struct {
	items []Product
}

func (r *memoryProductRepository) Create(p Product) Product {
	p.ID = fmt.Sprintf("PRD-%04d", len(r.items)+1)
	r.items = append(r.items, p)
	return p
}

func (r *memoryProductRepository) Get(id string) (Product, bool) {
	for _, p := range r.items {
		if p.ID == id {
			return p, true
		}
	}
	return Product{}, false
}

type memoryBatchRepository struct {
	items []Batch
}

func (r *memoryBatchRepository) Create(b Batch) Batch {
	b.ID = fmt.Sprintf("BAT-%04d", len(r.items)+1)
	r.items = append(r.items, b)
	return b
}

func (r *memoryBatchRepository) List(productID string) []Batch {
	var out []Batch
	for _, b := range r.items {
		if productID == "" || b.ProductID == productID {
			out = append(out, b)
		}
	}
	return out
}

func (r *memoryBatchRepository) Get(id string) (Batch, bool) {
	for _, b := range r.items {
		if b.ID == id {
			return b, true
		}
	}
	return Batch{}, false
}

func (r *memoryBatchRepository) Update(b Batch) error {
	for i := range r.items {
		if r.items[i].ID == b.ID {
			r.items[i] = b
			return nil
		}
	}
	return fmt.Errorf("batch %s not found", b.ID)
}

type memoryStockMovementRepository struct {
	items []StockMovement
}

func (r *memoryStockMovementRepository) Create(m StockMovement) StockMovement {
	m.ID = fmt.Sprintf("MOV-%04d", len(r.items)+1)
	r.items = append(r.items, m)
	return m
}

func (r *memoryStockMovementRepository) List(limit int) []StockMovement {
	if limit <= 0 || limit > len(r.items) {
		limit = len(r.items)
	}
	if limit == 0 {
		return nil
	}
	return r.items[len(r.items)-limit:]
}

type memoryAlertRepository struct {
	items []Alert
}

func (r *memoryAlertRepository) Create(a Alert) Alert {
	a.ID = fmt.Sprintf("ALR-%04d", len(r.items)+1)
	r.items = append(r.items, a)
	return a
}

func (r *memoryAlertRepository) List() []Alert {
	return r.items
}

func (r *memoryAlertRepository) UpdateStatus(id, note, resolver string) (Alert, error) {
	for i, a := range r.items {
		if a.ID == id {
			a.Status = "Resolved"
			a.Note = note
			a.Resolver = resolver
			a.Timestamp = "now"
			r.items[i] = a
			return a, nil
		}
	}
	return Alert{}, fmt.Errorf("alert %s not found", id)
}

func newMemoryProductRepository() ProductRepository { return &memoryProductRepository{} }
func newMemoryBatchRepository() BatchRepository { return &memoryBatchRepository{} }
func newMemoryStockMovementRepository() StockMovementRepository { return &memoryStockMovementRepository{} }
func newMemoryAlertRepository() AlertRepository { return &memoryAlertRepository{} }

func daysUntil(expiry string) int {
	t, err := time.Parse("01/2006", expiry)
	if err != nil {
		return -1
	}
	end := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC)
	return int(end.Sub(time.Now().UTC()).Hours() / 24)
}
