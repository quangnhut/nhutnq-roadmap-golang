package main

import (
	"errors"
	"fmt"
)

type Account struct {
	Owner   string
	Balance float64
}

// DepositByValue is the Step 1 bug: a value receiver gets a COPY of the
// Account, so the change is lost when the method returns.
func (a Account) DepositByValue(amount float64) {
	a.Balance += amount
}

// Deposit uses a pointer receiver: a points at the caller's Account,
// so the change sticks.
func (a *Account) Deposit(amount float64) {
	a.Balance += amount
}

// Withdraw also changes the balance, so it needs a pointer receiver too.
func (a *Account) Withdraw(amount float64) error {
	if amount > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amount
	return nil
}

func main() {
	acc := Account{Owner: "Nhut"}

	acc.DepositByValue(100)
	fmt.Println("after DepositByValue(100):", acc.Balance) // 0

	acc.Deposit(100)                                       // Go takes &acc for you
	fmt.Println("after Deposit(100):       ", acc.Balance) // 100

	if err := acc.Withdraw(30); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println("after Withdraw(30):       ", acc.Balance) // 70

	if err := acc.Withdraw(500); err != nil {
		fmt.Println("Withdraw(500) error:", err) // balance stays 70
	}
}
