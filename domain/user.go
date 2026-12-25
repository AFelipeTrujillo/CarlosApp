package domain

// Role identifies a user's application role.
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleFamily Role = "family"
)

// User is an authenticated family member.
type User struct {
	ID           int64
	Username     string
	PasswordHash string
	Role         Role
}
