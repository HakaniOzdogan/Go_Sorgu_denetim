package auth

import "golang.org/x/crypto/bcrypt"

// CheckPassword, kullanıcının girdiği düz metin şifreyi, veritabanında
// saklanan bcrypt hash ile karşılaştırır. Eşleşirse nil döner.
func CheckPassword(plainPassword, hashedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
}
