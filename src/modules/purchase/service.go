package purchase

import (
	"errors"
)

type PurchaseService struct {
	Orders  PurchaseOrderRepository
	GRNs    GRNRepository
	Returns PurchaseReturnRepository
}

func NewPurchaseService() *PurchaseService {
	return &PurchaseService{
		Orders:  newMemoryPurchaseOrderRepository(),
		GRNs:    newMemoryGRNRepository(),
		Returns: newMemoryPurchaseReturnRepository(),
	}
}

func (s *PurchaseService) CreatePurchaseOrder(input NewPurchaseOrder) (PurchaseOrder, error) {
	if len(input.Lines) == 0 {
		return PurchaseOrder{}, errors.New("at least one line required")
	}
	if input.Status == "" {
		input.Status = "Draft"
	}
	po := PurchaseOrder{
		SupplierID:     input.SupplierID,
		Reference:      input.Reference,
		DeliveryAddress: input.DeliveryAddress,
		Note:           input.Note,
		Lines:          input.Lines,
		Status:         input.Status,
	}
	return s.Orders.Create(po), nil
}

func (s *PurchaseService) SubmitPurchaseOrder(id string) (PurchaseOrder, error) {
	po, ok := s.Orders.Get(id)
	if !ok {
		return PurchaseOrder{}, errors.New("purchase order not found")
	}
	if po.Status != "Draft" {
		return po, errors.New("only draft can be submitted")
	}
	return s.Orders.UpdateStatus(id, "Sent")
}

func (s *PurchaseService) ReceivePurchaseOrder(id string) (PurchaseOrder, error) {
	po, ok := s.Orders.Get(id)
	if !ok {
		return PurchaseOrder{}, errors.New("purchase order not found")
	}
	if po.Status != "Sent" {
		return po, errors.New("only sent can be received")
	}
	return s.Orders.UpdateStatus(id, "Received")
}

func (s *PurchaseService) CancelPurchaseOrder(id string) (PurchaseOrder, error) {
	po, ok := s.Orders.Get(id)
	if !ok {
		return PurchaseOrder{}, errors.New("purchase order not found")
	}
	if po.Status == "Cancelled" {
		return po, nil
	}
	return s.Orders.UpdateStatus(id, "Cancelled")
}

func (s *PurchaseService) CreateGRN(input NewGRN) (GRN, error) {
	po, ok := s.Orders.Get(input.POID)
	if !ok {
		return GRN{}, errors.New("purchase order not found")
	}
	if po.Status != "Sent" && po.Status != "Received" {
		return GRN{}, errors.New("purchase order must be sent or received")
	}
	g := GRN{
		POID:       input.POID,
		SupplierID: input.SupplierID,
		InvoiceNo:  input.InvoiceNo,
		Lines:      input.Lines,
		MatchStatus: "matched",
	}
	return s.GRNs.Create(g), nil
}

func (s *PurchaseService) CreatePurchaseReturn(input PurchaseReturn) (PurchaseReturn, error) {
	if _, ok := s.GRNs.Get(input.GRNID); !ok {
		return PurchaseReturn{}, errors.New("grn not found")
	}
	r := PurchaseReturn{
		GRNID:   input.GRNID,
		Reason:  input.Reason,
		Reference: input.Reference,
	}
	return s.Returns.Create(r), nil
}
