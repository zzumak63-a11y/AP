package bank

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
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
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdraw amount must be greater than 0")
	}
	if amount > a.Balance {
		return errors.New("not enough money on the account")
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, fmt.Sprintf("Withdraw: -%.2f", amount))
	return nil
}
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
func (a *BankAccount) GetTransactions() []string {
	return a.transactions
}
func readLine(reader *bufio.Reader, question string) string {
	fmt.Print(question)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}
func readAmount(reader *bufio.Reader) (float64, bool) {
	text := readLine(reader, "Amount: ")
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		fmt.Println("Error: please enter a number")
		return 0, false
	}
	return value, true
}
func Run(reader *bufio.Reader) {
	account := NewBankAccount("KZ001", "Student")
	for {
		fmt.Println()
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. History 0. Back")
		choice := readLine(reader, "> ")
		switch choice {
		case "1":
			amount, ok := readAmount(reader)
			if !ok {
				continue
			}
			err := account.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit done.")
			}
		case "2":
			amount, ok := readAmount(reader)
			if !ok {
				continue
			}
			err := account.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdraw done.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			history := account.GetTransactions()
			if len(history) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range history {
				fmt.Printf("%d. %s\n", i+1, t)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
