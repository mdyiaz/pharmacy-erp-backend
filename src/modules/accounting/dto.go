package accounting

type Account struct {
	ID        string
	Code      string
	Name      string
	Class     string
	NormalSide string
}

type NewAccount struct {
	Code      string
	Name      string
	Class     string
	NormalSide string
}

type JournalLine struct {
	AccountID string
	Amount    float64
	Dr        float64
	Cr        float64
}

type NewJournalEntry struct {
	VoucherNo string
	Type      string
	Lines     []JournalLine
	Status    string
}

type JournalEntry struct {
	ID       string
	VoucherNo string
	Type     string
	Lines    []JournalLine
	Status   string
}

type PostingRule struct {
	ID              string
	Event          string
	DebitAccountID string
	CreditAccountID string
}
