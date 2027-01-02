package setup

import "fmt"

type BranchRepository interface {
	Create(b Branch) Branch
	List() []Branch
}

type RoleRepository interface {
	Create(r Role) Role
	List() []Role
}

type UserRepository interface {
	Create(u User) User
	List() []User
}

type SettingRepository interface {
	Set(k, v string)
	Get(k string) string
}

type BankAccountRepository interface {
	Create(b BankAccount) BankAccount
	List() []BankAccount
}

type memoryBranchRepository struct {
	items []Branch
}

func (r *memoryBranchRepository) Create(b Branch) Branch {
	b.ID = fmt.Sprintf("BR-%04d", len(r.items)+1)
	r.items = append(r.items, b)
	return b
}

func (r *memoryBranchRepository) List() []Branch {
	return r.items
}

type memoryRoleRepository struct {
	items []Role
}

func (r *memoryRoleRepository) Create(ro Role) Role {
	ro.ID = fmt.Sprintf("ROLE-%04d", len(r.items)+1)
	r.items = append(r.items, ro)
	return ro
}

func (r *memoryRoleRepository) List() []Role {
	return r.items
}

type memoryUserRepository struct {
	items []User
}

func (r *memoryUserRepository) Create(u User) User {
	u.ID = fmt.Sprintf("USR-%04d", len(r.items)+1)
	r.items = append(r.items, u)
	return u
}

func (r *memoryUserRepository) List() []User {
	return r.items
}

type memorySettingRepository struct {
	items map[string]string
}

func (r *memorySettingRepository) Set(k, v string) {
	r.items[k] = v
}

func (r *memorySettingRepository) Get(k string) string {
	return r.items[k]
}

type memoryBankAccountRepository struct {
	items []BankAccount
}

func (r *memoryBankAccountRepository) Create(b BankAccount) BankAccount {
	b.ID = fmt.Sprintf("BANK-%04d", len(r.items)+1)
	r.items = append(r.items, b)
	return b
}

func (r *memoryBankAccountRepository) List() []BankAccount {
	return r.items
}

func newMemoryBranchRepository() BranchRepository { return &memoryBranchRepository{} }
func newMemoryRoleRepository() RoleRepository { return &memoryRoleRepository{} }
func newMemoryUserRepository() UserRepository { return &memoryUserRepository{} }
func newMemorySettingRepository() SettingRepository { return &memorySettingRepository{items: map[string]string{}} }
func newMemoryBankAccountRepository() BankAccountRepository { return &memoryBankAccountRepository{} }
