package models

// User, "users" tablosundaki bir satırı temsil eder.
type User struct {
	ID           int
	Username     string
	PasswordHash string
	Role         string
}
