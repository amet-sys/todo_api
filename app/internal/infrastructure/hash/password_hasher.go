package hash

import (
	"crypto/sha256"
	"encoding/hex"
	"todo_api/internal/domain"
)

type Hasher struct {
	domain.PasswordHasher
}

func NewHasher() *Hasher{
	return &Hasher{}
}

func (h *Hasher) Hash(password string) string{
	hasher := sha256.New()
	hasher.Write([]byte(password))

	hashedPassword := hex.EncodeToString(hasher.Sum(nil))
	return hashedPassword
}

func (h *Hasher) Verify(plainPassword, hashedPassword string) bool{
	if plainPassword != hashedPassword{
		return false
	}
	
	return true
}