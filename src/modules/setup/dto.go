package setup

type Branch struct {
	ID       string
	Name     string
	Type     string
	Code     string
	Division string
	District string
	Thana    string
	MapPin   string
	Contact  string
	DGDA     DGDAInfo
	ModuleScopes []string
}

type DGDAInfo struct {
	Type, Number, Issue, Expiry string
}

type Role struct {
	ID        string
	Name      string
	Permissions []string
}

type User struct {
	ID           string
	Name         string
	Username     string
	Email        string
	Phone        string
	PasswordHash string
	RoleID       string
	BranchID     string
}

type Setting struct {
	Key   string
	Value string
}

type BankAccount struct {
	ID        string
	BankName  string
	AccountNo string
	Type      string
}
