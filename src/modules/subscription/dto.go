package subscription

type Plan struct {
	ID    string
	Name  string
	Price float64
	Cycle string
}

type NewPlan struct {
	Name  string
	Price float64
	Cycle string
}

type Subscription struct {
	ID           string
	PlanID      string
	PharmacyID  string
	Status       string
	Cycle       string
	NextDue     string
}

type PaymentRecord struct {
	ID             string
	SubscriptionID string
	Amount         float64
	PaidAt        string
	CoverageStart string
	CoverageEnd   string
}
