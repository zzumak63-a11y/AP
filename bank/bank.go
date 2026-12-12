package bank

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func NewBankAccount(number string, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, fmt.Sprintf("Deposit: +%.2f", amount))
	return nil
}
