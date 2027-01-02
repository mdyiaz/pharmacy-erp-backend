package purchase

import (
	"fmt"
)

type PurchaseOrderRepository interface {
	Create(po PurchaseOrder) PurchaseOrder
	Get(id string) (PurchaseOrder, bool)
	UpdateStatus(id, status string) (PurchaseOrder, error)
}

type GRNRepository interface {
	Create(g GRN) GRN
	List() []GRN
	Get(id string) (GRN, bool)
}

type PurchaseReturnRepository interface {
	Create(r PurchaseReturn) PurchaseReturn
	List() []PurchaseReturn
}

type memoryPurchaseOrderRepository struct {
	items []PurchaseOrder
}

func (r *memoryPurchaseOrderRepository) Create(po PurchaseOrder) PurchaseOrder {
	po.ID = fmt.Sprintf("PO-%04d", len(r.items)+1)
	r.items = append(r.items, po)
	return po
}

func (r *memoryPurchaseOrderRepository) Get(id string) (PurchaseOrder, bool) {
	for _, po := range r.items {
		if po.ID == id {
			return po, true
		}
	}
	return PurchaseOrder{}, false
}

func (r *memoryPurchaseOrderRepository) UpdateStatus(id, status string) (PurchaseOrder, error) {
	for i := range r.items {
		if r.items[i].ID == id {
			r.items[i].Status = status
			return r.items[i], nil
		}
	}
	return PurchaseOrder{}, fmt.Errorf("purchase order %s not found", id)
}

type memoryGRNRepository struct {
	items []GRN
}

func (r *memoryGRNRepository) Create(g GRN) GRN {
	g.ID = fmt.Sprintf("GRN-%04d", len(r.items)+1)
	r.items = append(r.items, g)
	return g
}

func (r *memoryGRNRepository) List() []GRN {
	return r.items
}

func (r *memoryGRNRepository) Get(id string) (GRN, bool) {
	for _, g := range r.items {
		if g.ID == id {
			return g, true
		}
	}
	return GRN{}, false
}

type memoryPurchaseReturnRepository struct {
	items []PurchaseReturn
}

func (r *memoryPurchaseReturnRepository) Create(pr PurchaseReturn) PurchaseReturn {
	pr.ID = fmt.Sprintf("PRN-%04d", len(r.items)+1)
	r.items = append(r.items, pr)
	return pr
}

func (r *memoryPurchaseReturnRepository) List() []PurchaseReturn {
	return r.items
}

func newMemoryPurchaseOrderRepository() PurchaseOrderRepository { return &memoryPurchaseOrderRepository{} }
func newMemoryGRNRepository() GRNRepository { return &memoryGRNRepository{} }
func newMemoryPurchaseReturnRepository() PurchaseReturnRepository { return &memoryPurchaseReturnRepository{} }
