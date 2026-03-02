package main

import (
	"errors"
	"fmt"
)

///////////////////////////////////////////////////////////////
//////////////////////// STATE PATTERN ////////////////////////
///////////////////////////////////////////////////////////////

/*
WHY STATE?

ATM behavior changes depending on its state.

Example:
- In Idle state → cannot withdraw
- In HasCard state → must authenticate first
- In Authenticated state → can withdraw

Without State pattern:
Huge if-else everywhere checking current state.

State pattern encapsulates behavior per state.
*/

type ATMState interface {
	InsertCard(card string) error
	EnterPIN(pin int) error
	Withdraw(amount int) error
	EjectCard() error
}

///////////////////////////////////////////////////////////////
//////////////////////// ATM STRUCT ///////////////////////////
///////////////////////////////////////////////////////////////

type ATM struct {
	state        ATMState
	balance      int
	cashMachine  *CashDispenser
	correctPIN   int
	cardInserted bool
}

func NewATM(balance int) *ATM {
	atm := &ATM{
		balance:    balance,
		correctPIN: 1234,
	}
	atm.cashMachine = NewCashDispenser()
	atm.state = &IdleState{atm: atm}
	return atm
}

func (a *ATM) setState(s ATMState) {
	a.state = s
}

///////////////////////////////////////////////////////////////
//////////////////////// IDLE STATE ///////////////////////////
///////////////////////////////////////////////////////////////

type IdleState struct {
	atm *ATM
}

func (s *IdleState) InsertCard(card string) error {
	fmt.Println("Card inserted")
	s.atm.cardInserted = true
	s.atm.setState(&HasCardState{atm: s.atm})
	return nil
}

func (s *IdleState) EnterPIN(pin int) error {
	return errors.New("insert card first")
}

func (s *IdleState) Withdraw(amount int) error {
	return errors.New("insert card first")
}

func (s *IdleState) EjectCard() error {
	return errors.New("no card to eject")
}

///////////////////////////////////////////////////////////////
//////////////////////// HAS CARD STATE ///////////////////////
///////////////////////////////////////////////////////////////

type HasCardState struct {
	atm *ATM
}

func (s *HasCardState) InsertCard(card string) error {
	return errors.New("card already inserted")
}

func (s *HasCardState) EnterPIN(pin int) error {
	if pin != s.atm.correctPIN {
		return errors.New("incorrect PIN")
	}
	fmt.Println("PIN correct")
	s.atm.setState(&AuthenticatedState{atm: s.atm})
	return nil
}

func (s *HasCardState) Withdraw(amount int) error {
	return errors.New("authenticate first")
}

func (s *HasCardState) EjectCard() error {
	fmt.Println("Card ejected")
	s.atm.setState(&IdleState{atm: s.atm})
	return nil
}

///////////////////////////////////////////////////////////////
//////////////////// AUTHENTICATED STATE //////////////////////
///////////////////////////////////////////////////////////////

type AuthenticatedState struct {
	atm *ATM
}

func (s *AuthenticatedState) InsertCard(card string) error {
	return errors.New("card already inserted")
}

func (s *AuthenticatedState) EnterPIN(pin int) error {
	return errors.New("already authenticated")
}

func (s *AuthenticatedState) Withdraw(amount int) error {
	if amount > s.atm.balance {
		return errors.New("insufficient balance")
	}
	fmt.Println("Processing withdrawal:", amount)
	s.atm.balance -= amount
	s.atm.cashMachine.Dispense(amount)
	return nil
}

func (s *AuthenticatedState) EjectCard() error {
	fmt.Println("Card ejected")
	s.atm.setState(&IdleState{atm: s.atm})
	return nil
}

///////////////////////////////////////////////////////////////
//////////////////// CHAIN OF RESPONSIBILITY //////////////////
///////////////////////////////////////////////////////////////

/*
WHY CHAIN OF RESPONSIBILITY?

Cash dispensing logic depends on denominations.

Instead of:
if amount >= 1000 { ... }
if amount >= 500 { ... }

We chain handlers:
1000 → 500 → 100

Each handler processes its part and forwards remainder.
*/

type CashDispenser struct {
	next  *CashDispenser
	denom int
}

func NewCashDispenser() *CashDispenser {
	hundred := &CashDispenser{denom: 100}
	fiveHundred := &CashDispenser{denom: 500, next: hundred}
	thousand := &CashDispenser{denom: 1000, next: fiveHundred}
	return thousand
}

func (c *CashDispenser) Dispense(amount int) {
	if amount >= c.denom {
		count := amount / c.denom
		fmt.Printf("Dispensing %d notes of %d\n", count, c.denom)
		amount = amount % c.denom
	}
	if amount > 0 && c.next != nil {
		c.next.Dispense(amount)
	}
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {

	atm := NewATM(10000)

	atm.state.InsertCard("card123")
	atm.state.EnterPIN(1234)
	atm.state.Withdraw(2600)
	atm.state.EjectCard()
}
