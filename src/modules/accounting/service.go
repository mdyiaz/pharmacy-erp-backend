package accounting

import (
	"errors"
	"fmt"
)

type AccountingService struct {
	Accounts []Account
	Entries []JournalEntry
	Rules []PostingRule
}

func NewAccountingService() *AccountingService {
	s := &AccountingService{}
	s.seedAccounts()
	s.Rules = append(s.Rules, PostingRule{ID: "RUL-0001", Event: "sale", DebitAccountID: "ACC-0001", CreditAccountID: "ACC-0002"})
	return s
}

func (s *AccountingService) seedAccounts() {
	s.Accounts = append(s.Accounts,
		Account{ID: "ACC-0001", Code: "1000", Name: "Cash", Class: "Asset", NormalSide: "Dr"},
		Account{ID: "ACC-0002", Code: "4000", Name: "Sales", Class: "Revenue", NormalSide: "Cr"},
		Account{ID: "ACC-0003", Code: "5000", Name: "Purchases", Class: "Expense", NormalSide: "Dr"},
	)
}

func (s *AccountingService) CreateAccount(input NewAccount) (Account, error) {
	if input.Code == "" || input.Name == "" {
		return Account{}, errors.New("code and name required")
	}
	a := Account{
		Code:      input.Code,
		Name:      input.Name,
		Class:     input.Class,
		NormalSide: input.NormalSide,
	}
	a.ID = fmt.Sprintf("ACC-%04d", len(s.Accounts)+1)
	s.Accounts = append(s.Accounts, a)
	return a, nil
}

func (s *AccountingService) CreateJournalEntry(input NewJournalEntry) (JournalEntry, error) {
	if input.VoucherNo == "" {
		return JournalEntry{}, errors.New("voucher no required")
	}
	if input.Status == "" {
		input.Status = "posted"
	}
	e := JournalEntry{
		VoucherNo: input.VoucherNo,
		Type:      input.Type,
		Lines:     input.Lines,
		Status:    input.Status,
	}
	e.ID = fmt.Sprintf("JE-%04d", len(s.Entries)+1)
	s.Entries = append(s.Entries, e)
	return e, nil
}

func (s *AccountingService) SetDraftStatus(id, status string) (JournalEntry, error) {
	for i := range s.Entries {
		if s.Entries[i].ID == id {
			s.Entries[i].Status = status
			return s.Entries[i], nil
		}
	}
	return JournalEntry{}, fmt.Errorf("entry %s not found", id)
}
