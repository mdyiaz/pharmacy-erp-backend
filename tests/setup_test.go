package tests

import (
	"testing"

	"pharmacy-erp-backend/src/modules/setup"
)

func TestSetupCreateBranchRoleUserSetting(t *testing.T) {
	s := setup.NewSetupService()
	b, err := s.CreateBranch(setup.Branch{Name: "Branch 1", Type: "Outlet"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.CreateRole(setup.Role{Name: "Pharmacist"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateUser(setup.User{Username: "user1", Name: "John", RoleID: r.ID, BranchID: b.ID}); err != nil {
		t.Fatal(err)
	}
	s.SetSetting("currency", "BDT")
	if s.GetSetting("currency") != "BDT" {
		t.Fatal("expected BDT")
	}
}

func TestSetupDuplicateUsername(t *testing.T) {
	s := setup.NewSetupService()
	_, err := s.CreateUser(setup.User{Username: "user1"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateUser(setup.User{Username: "user1"})
	if err == nil {
		t.Fatal("expected duplicate username error")
	}
}
