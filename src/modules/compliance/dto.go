package compliance

type Licence struct {
	ID      string
	BranchID string
	Type    string
	Number  string
	Issue   string
	Expiry  string
}

type ControlledDrugLog struct {
	ID                    string
	DrugName              string
	Date                  string
	TwoPersonVerify       bool
	WitnessPIN            string
	DailyReconciliation   bool
	BM27                  bool
}
