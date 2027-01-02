package compliance

import (
	"errors"
	"fmt"
)

type ComplianceService struct {
	Licences []Licence
	Logs     []ControlledDrugLog
}

func NewComplianceService() *ComplianceService {
	return &ComplianceService{}
}

func (s *ComplianceService) CreateLicence(input Licence) (Licence, error) {
	if input.BranchID == "" || input.Number == "" {
		return Licence{}, errors.New("branchID and number required")
	}
	l := input
	l.ID = fmt.Sprintf("LIC-%04d", len(s.Licences)+1)
	s.Licences = append(s.Licences, l)
	return l, nil
}

func (s *ComplianceService) CreateControlledDrugLog(input ControlledDrugLog) (ControlledDrugLog, error) {
	if input.DrugName == "" || input.Date == "" {
		return ControlledDrugLog{}, errors.New("drugName and date required")
	}
	l := input
	l.ID = fmt.Sprintf("CDL-%04d", len(s.Logs)+1)
	s.Logs = append(s.Logs, l)
	return l, nil
}
