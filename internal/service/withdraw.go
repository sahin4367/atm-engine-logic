package service

import (
	"atm-engine/internal/domain"
	"errors"
)

type ATMService struct {
	Card    *domain.Card
	Account *domain.Account
}

func NewATMService() *ATMService {
	return &ATMService{
		// Test üçün default kart və balans
		Card:    &domain.Card{Number: "4169XXXX", PIN: "1234", IsInserted: false, IsVerified: false},
		Account: &domain.Account{BalanceAZN: 1000.0},
	}
}

func (s *ATMService) InsertCard() string {
	s.Card.IsInserted = true
	return "Kart daxil edildi. Zəhmət olmasa PIN kodu yazın."
}

func (s *ATMService) VerifyPIN(pin string) error {
	if !s.Card.IsInserted {
		return errors.New("əvvəlcə kartı daxil edin")
	}
	if s.Card.PIN != pin {
		return errors.New("PIN kod yanlışdır")
	}
	s.Card.IsVerified = true
	return nil
}

func (s *ATMService) Withdraw(amount float64) (float64, error) {
	if !s.Card.IsVerified {
		return 0, errors.New("icazə rədd edildi: PIN təsdiqlənməyib")
	}
	if amount <= 0 {
		return 0, errors.New("məbləğ 0-dan böyük olmalıdır")
	}
	if amount > s.Account.BalanceAZN {
		return 0, errors.New("balans kifayət deyil")
	}

	s.Account.BalanceAZN -= amount
	return s.Account.BalanceAZN, nil
}
