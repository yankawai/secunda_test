package domain

import "time"

type TeamRole string

const (
	RoleOwner  TeamRole = "owner"
	RoleAdmin  TeamRole = "admin"
	RoleMember TeamRole = "member"
)

type Team struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedBy int64     `json:"created_by"`
	Role      TeamRole  `json:"role,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (r TeamRole) CanInvite() bool {
	return r == RoleOwner || r == RoleAdmin
}

func (r TeamRole) Valid() bool {
	return r == RoleOwner || r == RoleAdmin || r == RoleMember
}
