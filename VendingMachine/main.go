package main

import (
	"errors"
	"fmt"
)

///////////////////////////////////////////////////////////////
//////////////////////// PRODUCT ///////////////////////////////
///////////////////////////////////////////////////////////////

type Product struct {
	Name  string
	Price int
	Stock int
}

///////////////////////////////////////////////////////////////
//////////////////////// STATE PATTERN ////////////////////////
///////////////////////////////////////////////////////////////

/*
WHY STATE PATTERN?

Vending machine behavior changes based on state:

- Idle → Accepts product selection
- HasMoney → Accepts coins
- Dispense → Dispenses product
- OutOfStock → Rejects transaction

Without State pattern:
Huge if-else blocks checking current state everywhere.

State pattern encapsulates behavior per state.
*/

type State interface {
	SelectProduct(name string) error
	InsertCoin(amount int) error
	Dispense() error
	Cancel() error
}

///////////////////////////////////////////////////////////////
//////////////////////// VENDING MACHINE //////////////////////
///////////////////////////////////////////////////////////////

type VendingMachine struct {
	state         State
	products      map[string]*Product
	selected      *Product
	insertedMoney int
}

func NewVendingMachine() *VendingMachine {
	vm := &VendingMachine{
		products: make(map[string]*Product),
	}
	vm.state = &IdleState{vm: vm}
	return vm
}

func (v *VendingMachine) setState(s State) {
	v.state = s
}

///////////////////////////////////////////////////////////////
//////////////////////// IDLE STATE ///////////////////////////
///////////////////////////////////////////////////////////////

type IdleState struct {
	vm *VendingMachine
}

func (s *IdleState) SelectProduct(name string) error {
	product, ok := s.vm.products[name]
	if !ok {
		return errors.New("product not found")
	}
	if product.Stock <= 0 {
		s.vm.setState(&OutOfStockState{vm: s.vm})
		return errors.New("product out of stock")
	}

	s.vm.selected = product
	s.vm.setState(&HasMoneyState{vm: s.vm})
	fmt.Println("Product selected:", name)
	return nil
}

func (s *IdleState) InsertCoin(amount int) error {
	return errors.New("select product first")
}

func (s *IdleState) Dispense() error {
	return errors.New("select product first")
}

func (s *IdleState) Cancel() error {
	return errors.New("no transaction to cancel")
}

///////////////////////////////////////////////////////////////
//////////////////////// HAS MONEY STATE //////////////////////
///////////////////////////////////////////////////////////////

type HasMoneyState struct {
	vm *VendingMachine
}

func (s *HasMoneyState) SelectProduct(name string) error {
	return errors.New("product already selected")
}

func (s *HasMoneyState) InsertCoin(amount int) error {
	s.vm.insertedMoney += amount
	fmt.Println("Inserted:", amount, "Total:", s.vm.insertedMoney)
	return nil
}

func (s *HasMoneyState) Dispense() error {
	if s.vm.insertedMoney < s.vm.selected.Price {
		return errors.New("insufficient money")
	}

	s.vm.setState(&DispenseState{vm: s.vm})
	return s.vm.state.Dispense()
}

func (s *HasMoneyState) Cancel() error {
	fmt.Println("Transaction cancelled. Returning:", s.vm.insertedMoney)
	s.vm.insertedMoney = 0
	s.vm.selected = nil
	s.vm.setState(&IdleState{vm: s.vm})
	return nil
}

///////////////////////////////////////////////////////////////
//////////////////////// DISPENSE STATE ///////////////////////
///////////////////////////////////////////////////////////////

type DispenseState struct {
	vm *VendingMachine
}

func (s *DispenseState) SelectProduct(name string) error {
	return errors.New("dispensing in progress")
}

func (s *DispenseState) InsertCoin(amount int) error {
	return errors.New("dispensing in progress")
}

func (s *DispenseState) Dispense() error {
	product := s.vm.selected
	product.Stock--

	change := s.vm.insertedMoney - product.Price

	fmt.Println("Dispensing:", product.Name)
	fmt.Println("Returning change:", change)

	s.vm.insertedMoney = 0
	s.vm.selected = nil

	s.vm.setState(&IdleState{vm: s.vm})
	return nil
}

func (s *DispenseState) Cancel() error {
	return errors.New("cannot cancel during dispense")
}

///////////////////////////////////////////////////////////////
//////////////////////// OUT OF STOCK STATE ///////////////////
///////////////////////////////////////////////////////////////

type OutOfStockState struct {
	vm *VendingMachine
}

func (s *OutOfStockState) SelectProduct(name string) error {
	return errors.New("selected product is out of stock")
}

func (s *OutOfStockState) InsertCoin(amount int) error {
	return errors.New("cannot insert money, product unavailable")
}

func (s *OutOfStockState) Dispense() error {
	return errors.New("no product to dispense")
}

func (s *OutOfStockState) Cancel() error {
	s.vm.setState(&IdleState{vm: s.vm})
	return nil
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {

	vm := NewVendingMachine()

	// Add products
	vm.products["Coke"] = &Product{Name: "Coke", Price: 20, Stock: 5}
	vm.products["Pepsi"] = &Product{Name: "Pepsi", Price: 15, Stock: 2}

	vm.state.SelectProduct("Coke")
	vm.state.InsertCoin(10)
	vm.state.InsertCoin(10)
	vm.state.Dispense()
}
