package bank

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdrawal", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func Run() {
	account := BankAccount{
		AccountNumber: "KZ001",
		HolderName:    "Arsen",
		Balance:       0,
		Transactions:  make([]Transaction, 0),
	}
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		switch readLine(reader) {
		case "1":
			fmt.Print("Amount: ")
			amount, err := readAmount(reader)
			if err == nil {
				err = account.Deposit(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			fmt.Print("Amount: ")
			amount, err := readAmount(reader)
			if err == nil {
				err = account.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, transaction := range account.Transactions {
				fmt.Printf("%d. %s: %.2f\n", i+1, transaction.Type, transaction.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func readLine(reader *bufio.Reader) string {
	value, _ := reader.ReadString('\n')
	return strings.TrimSpace(value)
}

func readAmount(reader *bufio.Reader) (float64, error) {
	value := readLine(reader)
	amount, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, errors.New("please enter a valid number")
	}
	return amount, nil
}
