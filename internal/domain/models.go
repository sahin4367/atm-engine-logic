package domain

import "time"

type User struct {
	ID       int
	FullName string
}

type Card struct {
	Number     string
	PIN        string
	IsInserted bool
	IsVerified bool
}
type Account struct {
	ID         int
	UserID     int
	BalanceAZN float64
}

type Transaction struct {
	ID        string
	AccountID int
	Amount    float64
	Status    string // PENDING, COMPLETED, FAILED
	CreatedAt time.Time
}
