package subscription

import (
	"errors"
	"fmt"
	"time"
)

type SubscriptionService struct {
	Plans        []Plan
	Subscriptions []Subscription
	Payments     []PaymentRecord
}

func NewSubscriptionService() *SubscriptionService {
	return &SubscriptionService{}
}

func (s *SubscriptionService) CreatePlan(input NewPlan) (Plan, error) {
	if input.Name == "" || input.Price <= 0 || (input.Cycle != "monthly" && input.Cycle != "yearly") {
		return Plan{}, errors.New("invalid plan")
	}
	p := Plan{
		Name:  input.Name,
		Price: input.Price,
		Cycle: input.Cycle,
	}
	p.ID = fmt.Sprintf("PLAN-%04d", len(s.Plans)+1)
	s.Plans = append(s.Plans, p)
	return p, nil
}

func (s *SubscriptionService) Subscribe(planID, pharmacyID string) (Subscription, error) {
	var plan Plan
	found := false
	for _, p := range s.Plans {
		if p.ID == planID {
			plan = p
			found = true
			break
		}
	}
	if !found {
		return Subscription{}, errors.New("plan not found")
	}
	sub := Subscription{ID: fmt.Sprintf("SUB-%04d", len(s.Subscriptions)+1), PlanID: planID, PharmacyID: pharmacyID, Status: "active", Cycle: plan.Cycle}
	sub.NextDue = addCycle(time.Now(), plan.Cycle)
	s.Subscriptions = append(s.Subscriptions, sub)
	return sub, nil
}

func addCycle(t time.Time, cycle string) string {
	if cycle == "monthly" {
		return t.AddDate(0, 1, 0).Format(time.RFC3339)
	}
	return t.AddDate(1, 0, 0).Format(time.RFC3339)
}

func (s *SubscriptionService) RunDailyCron() {
	today := time.Now()
	for i := range s.Subscriptions {
		sub := &s.Subscriptions[i]
		if sub.Status != "active" {
			continue
		}
		next, err := time.Parse(time.RFC3339, sub.NextDue)
		if err != nil || next.After(today) {
			continue
		}
		daysPast := int(today.Sub(next).Hours() / 24)
		if daysPast > 7 {
			sub.Status = "overdue"
		} else {
			sub.Status = "grace"
		}
	}
}

func (s *SubscriptionService) RecordPayment(paymentID, subscriptionID string, amount float64) (PaymentRecord, error) {
	var sub *Subscription
	for i := range s.Subscriptions {
		if s.Subscriptions[i].ID == subscriptionID {
			sub = &s.Subscriptions[i]
			break
		}
	}
	if sub == nil {
		return PaymentRecord{}, errors.New("subscription not found")
	}
	now := time.Now()
	rec := PaymentRecord{ID: fmt.Sprintf("PAY-%04d", len(s.Payments)+1), SubscriptionID: subscriptionID, Amount: amount, PaidAt: now.Format(time.RFC3339), CoverageStart: now.Format(time.RFC3339), CoverageEnd: addCycle(now, sub.Cycle)}
	sub.Status = "active"
	sub.NextDue = rec.CoverageEnd
	s.Payments = append(s.Payments, rec)
	return rec, nil
}
