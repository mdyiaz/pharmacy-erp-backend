package online

import (
	"errors"
	"fmt"
)

type OnlineOTCService struct {
	Orders []OTCOrder
}

func NewOnlineOTCService() *OnlineOTCService {
	return &OnlineOTCService{}
}

func (s *OnlineOTCService) nextID() string {
	return fmt.Sprintf("ONL-%04d", len(s.Orders)+1)
}

func (s *OnlineOTCService) CreateOTCOrder(input NewOTCOrder) (OTCOrder, error) {
	if len(input.Items) == 0 {
		return OTCOrder{}, errors.New("at least one item required")
	}
	o := OTCOrder{
		ID:           s.nextID(),
		Items:        input.Items,
		Status:       "pending",
		PaymentMethod: input.PaymentMethod,
		CustomerID:   input.CustomerID,
		CreatedAt:    "now",
	}
	s.Orders = append(s.Orders, o)
	return o, nil
}

func (s *OnlineOTCService) ConfirmOrder(id string) (OTCOrder, error) {
	if !s.setStatus(id, "confirmed") {
		return OTCOrder{}, errors.New("order not found or wrong status")
	}
	o, ok := s.get(id)
	if !ok {
		return OTCOrder{}, errors.New("order not found")
	}
	return o, nil
}

func (s *OnlineOTCService) MarkReady(id string) (OTCOrder, error) {
	if !s.setStatus(id, "ready") {
		return OTCOrder{}, errors.New("order not found or wrong status")
	}
	o, ok := s.get(id)
	if !ok {
		return OTCOrder{}, errors.New("order not found")
	}
	return o, nil
}

func (s *OnlineOTCService) CompleteOrder(id string) (OTCOrder, error) {
	if !s.setStatus(id, "completed") {
		return OTCOrder{}, errors.New("order not found or wrong status")
	}
	o, ok := s.get(id)
	if !ok {
		return OTCOrder{}, errors.New("order not found")
	}
	return o, nil
}

func (s *OnlineOTCService) CancelOrder(id string) (OTCOrder, error) {
	o, ok := s.get(id)
	if !ok {
		return OTCOrder{}, errors.New("order not found")
	}
	if o.Status == "completed" {
		return o, errors.New("cannot cancel completed")
	}
	o.Status = "cancelled"
	return o, nil
}

func (s *OnlineOTCService) setStatus(id, status string) bool {
	for i := range s.Orders {
		if s.Orders[i].ID == id {
			switch status {
			case "confirmed":
				if s.Orders[i].Status != "pending" {
					return false
				}
				s.Orders[i].Status = status
			case "ready":
				if s.Orders[i].Status != "confirmed" {
					return false
				}
				s.Orders[i].Status = status
			case "completed":
				if s.Orders[i].Status != "ready" {
					return false
				}
				s.Orders[i].Status = status
			}
			return true
		}
	}
	return false
}

func (s *OnlineOTCService) get(id string) (OTCOrder, bool) {
	for _, o := range s.Orders {
		if o.ID == id {
			return o, true
		}
	}
	return OTCOrder{}, false
}
