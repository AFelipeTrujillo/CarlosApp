package auth

// Hasher adapts bcrypt helpers to services.PasswordHasher.
type Hasher struct{}

func (Hasher) Hash(password string) (string, error) {
	return HashPassword(password)
}

func (Hasher) Verify(hash, password string) bool {
	return VerifyPassword(hash, password)
}
