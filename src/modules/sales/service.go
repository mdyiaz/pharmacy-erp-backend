package sales

import (
	"errors"
	"fmt"
	"math"
)

type SalesService struct {
	Sales []Sale
	Shifts []Shift
	Due map[string]float64
}

func NewSalesService() *SalesService {
	return &SalesService{Due: map[string]float64{}}
}

func nextID(prefix string, n int) string {
	return fmt.Sprintf("%s-%04d", prefix, n)
}

func (s *SalesService) CreateSale(input NewSale) (Sale, error) {
	if len(input.Items) == 0 {
		return Sale{}, errors.New("at least one item required")
	}
	total := 0.0
	for _, it := range input.Items {
		total += float64(it.Qty) * it.MRP
	}
	total = math.Round(total*100) / 100
	sale := Sale{ID: nextID("SAL", len(s.Sales)+1), Items: input.Items, Total: total, PaymentMethod: input.PaymentMethod, Status: "Completed", CustomerID: input.CustomerID}
	s.Sales = append(s.Sales, sale)
	if input.PaymentMethod == "due" && input.CustomerID != "" {
		s.Due[input.CustomerID] += total
	}
	return sale, nil
}

func (s *SalesService) CollectDue(customerID string) (float64, error) {
	d, ok := s.Due[customerID]
	if !ok || d <= 0 {
		return 0, nil
	}
	delete(s.Due, customerID)
	return d, nil
}

func (s *SalesService) CreateShift(input Shift) (Shift, error) {
	if input.CashierPIN == "" || len(input.CashierPIN) != 4 {
		return Shift{}, errors.New("cashier PIN must be 4 digits")
	}
	sh := input
	sh.ID = nextID("SHIFT", len(s.Shifts)+1)
	s.Shifts = append(s.Shifts, sh)
	return sh, nil
}

func (s *SalesService) CloseShift(shiftID string, actualCash float64) (Shift, error) {
	for i := range s.Shifts {
		if s.Shifts[i].ID == shiftID {
			s.Shifts[i].ActualCash = actualCash
			s.Shifts[i].ClosedAt = "now"
			s.Shifts[i].Discrepancy = actualCash != s.Shifts[i].OpeningFloat
			return s.Shifts[i], nil
		}
	}
	return Shift{}, errors.New("shift not found")
}

func (s *SalesService) ListSales() []Sale {
	return s.Sales
}

func (s *SalesService) DueFor(customerID string) float64 {
	return s.Due[customerID]
}
