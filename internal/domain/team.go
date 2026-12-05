package domain

const (
	Admin        = "admin"
	Collaborator = "collaborator"
)

type Member struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

type Invitation struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	ExpiresAt string `json:"expiresAt"`
	Status    string `json:"status"`
}
