package inventory

import (
	"errors"
	"sort"
)

type InventoryService struct {
	Products  ProductRepository
	Batches    BatchRepository
	Movements StockMovementRepository
	Alerts    AlertRepository
}

func NewInventoryService() *InventoryService {
	return &InventoryService{
		Products:  newMemoryProductRepository(),
		Batches:   newMemoryBatchRepository(),
		Movements: newMemoryStockMovementRepository(),
		Alerts:    newMemoryAlertRepository(),
	}
}

func (s *InventoryService) CreateProduct(input NewProduct) (Product, error) {
	if input.Name == "" {
		return Product{}, errors.New("name is required")
	}
	p := Product{
		Name:          input.Name,
		Generic:       input.Generic,
		DosageForm:    input.DosageForm,
		Strength:      input.Strength,
		Manufacturer:  input.Manufacturer,
		Category:      input.Category,
		PackSize:      input.PackSize,
		MRP:           input.MRP,
		Barcode:       input.Barcode,
		SKU:           input.SKU,
		ColdChain:     input.ColdChain,
	}
	return s.Products.Create(p), nil
}

func (s *InventoryService) AddBatch(input NewBatch) (Batch, error) {
	if input.BatchNo == "" {
		return Batch{}, errors.New("batch no is required")
	}
	if _, ok := s.Products.Get(input.ProductID); !ok {
		return Batch{}, errors.New("product not found")
	}
	b := Batch{
		ProductID:    input.ProductID,
		BatchNo:      input.BatchNo,
		Expiry:       input.Expiry,
		Cost:         input.Cost,
		Qty:          input.Qty,
		ShelfLocation: input.ShelfLocation,
	}
	return s.Batches.Create(b), nil
}

func (s *InventoryService) AdjustStock(batchID string, delta int, reason, reference string) (StockMovement, error) {
	b, ok := s.Batches.Get(batchID)
	if !ok {
		return StockMovement{}, errors.New("batch not found")
	}
	newQty := b.Qty + delta
	if newQty < 0 {
		return StockMovement{}, errors.New("stock cannot be negative")
	}
	b.Qty = newQty
	if err := s.Batches.Update(b); err != nil {
		return StockMovement{}, err
	}
	m := StockMovement{Type: "ADJUST", EntityID: batchID, Qty: delta, Reason: reason, Reference: reference, Timestamp: "now"}
	return s.Movements.Create(m), nil
}

func (s *InventoryService) SaleFEFO(productID string, qty int) error {
	if qty <= 0 {
		return errors.New("qty must be positive")
	}
	batches := s.Batches.List(productID)
	var available []Batch
	total := 0
	for _, b := range batches {
		if b.Qty > 0 {
			available = append(available, b)
			total += b.Qty
		}
	}
	if total < qty {
		return errors.New("insufficient stock")
	}
	sort.Slice(available, func(i, j int) bool {
		return available[i].Expiry < available[j].Expiry
	})
	remaining := qty
	for _, b := range available {
		if remaining == 0 {
			break
		}
		take := b.Qty
		if take > remaining {
			take = remaining
		}
		b.Qty -= take
		remaining -= take
		if err := s.Batches.Update(b); err != nil {
			return err
		}
	}
	m := StockMovement{Type: "SALE", EntityID: productID, Qty: -qty, Reason: "Sale", Timestamp: "now"}
	s.Movements.Create(m)
	return nil
}

func (s *InventoryService) GetAlerts() []Alert {
	var alerts []Alert
	seen := map[string]bool{}
	for _, b := range s.Batches.List("") {
		days := daysUntil(b.Expiry)
		var t string
		if days <= 30 {
			t = "Critical"
		} else if days <= 60 {
			t = "Warning"
		} else if days <= 90 {
			t = "Advisory"
		} else {
			continue
		}
		key := b.ID + ":" + t
		if seen[key] {
			continue
		}
		seen[key] = true
		a := Alert{EntityID: b.ID, Type: t, Status: "Active", Timestamp: "now"}
		alerts = append(alerts, s.Alerts.Create(a))
	}
	return alerts
}

func (s *InventoryService) ResolveAlert(id, note, resolver string) (Alert, error) {
	return s.Alerts.UpdateStatus(id, note, resolver)
}

func (s *InventoryService) ListBatches(productID string) []Batch {
	return s.Batches.List(productID)
}

func (s *InventoryService) ListMovements(limit int) []StockMovement {
	return s.Movements.List(limit)
}
