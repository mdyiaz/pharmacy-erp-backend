package setup

import "errors"

type SetupService struct {
	Branches BranchRepository
	Roles    RoleRepository
	Users    UserRepository
	Settings SettingRepository
	Banks    BankAccountRepository
}

func NewSetupService() *SetupService {
	return &SetupService{
		Branches: newMemoryBranchRepository(),
		Roles:    newMemoryRoleRepository(),
		Users:    newMemoryUserRepository(),
		Settings: newMemorySettingRepository(),
		Banks:    newMemoryBankAccountRepository(),
	}
}

func (s *SetupService) CreateBranch(b Branch) (Branch, error) {
	if b.Name == "" {
		return Branch{}, errors.New("name required")
	}
	return s.Branches.Create(b), nil
}

func (s *SetupService) CreateRole(r Role) (Role, error) {
	if r.Name == "" {
		return Role{}, errors.New("name required")
	}
	return s.Roles.Create(r), nil
}

func (s *SetupService) CreateUser(u User) (User, error) {
	if u.Username == "" {
		return User{}, errors.New("username required")
	}
	for _, existing := range s.Users.List() {
		if existing.Username == u.Username {
			return User{}, errors.New("username already exists")
		}
	}
	return s.Users.Create(u), nil
}

func (s *SetupService) SetSetting(k, v string) {
	s.Settings.Set(k, v)
}

func (s *SetupService) GetSetting(k string) string {
	return s.Settings.Get(k)
}
