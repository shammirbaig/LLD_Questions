package main

import "fmt"

///////////////////////////////////////////////////////////////
//////////////////////// COMPONENT /////////////////////////////
///////////////////////////////////////////////////////////////

/*
Component defines common interface.

All concrete objects AND decorators implement this.
*/

type Coffee interface {
	Cost() float64
	Description() string
}

///////////////////////////////////////////////////////////////
//////////////////////// CONCRETE COMPONENT ////////////////////
///////////////////////////////////////////////////////////////

/*
Base object.
This is the original object we want to decorate.
*/

type SimpleCoffee struct{}

func (s *SimpleCoffee) Cost() float64 {
	return 100
}

func (s *SimpleCoffee) Description() string {
	return "Simple Coffee"
}

///////////////////////////////////////////////////////////////
//////////////////////// DECORATOR BASE ////////////////////////
///////////////////////////////////////////////////////////////

/*
Decorator wraps Coffee interface.

Key idea:
Decorator also implements Coffee.
So it can wrap another Coffee.

This enables chaining.
*/

type CoffeeDecorator struct {
	coffee Coffee
}

func (d *CoffeeDecorator) Cost() float64 {
	return d.coffee.Cost()
}

func (d *CoffeeDecorator) Description() string {
	return d.coffee.Description()
}

///////////////////////////////////////////////////////////////
//////////////////////// CONCRETE DECORATORS ///////////////////
///////////////////////////////////////////////////////////////

/*
MilkDecorator adds extra cost and description.

Notice:
- It wraps existing Coffee.
- Calls wrapped.Cost()
- Adds additional behavior.
*/

type MilkDecorator struct {
	CoffeeDecorator
}

func NewMilkDecorator(c Coffee) Coffee {
	return &MilkDecorator{
		CoffeeDecorator{coffee: c},
	}
}

func (m *MilkDecorator) Cost() float64 {
	return m.coffee.Cost() + 20
}

func (m *MilkDecorator) Description() string {
	return m.coffee.Description() + " + Milk"
}

///////////////////////////////////////////////////////////////

type SugarDecorator struct {
	CoffeeDecorator
}

func NewSugarDecorator(c Coffee) Coffee {
	return &SugarDecorator{
		CoffeeDecorator{coffee: c},
	}
}

func (s *SugarDecorator) Cost() float64 {
	return s.coffee.Cost() + 10
}

func (s *SugarDecorator) Description() string {
	return s.coffee.Description() + " + Sugar"
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {

	var coffee Coffee = &SimpleCoffee{}

	// Dynamically decorate
	coffee = NewMilkDecorator(coffee)
	coffee = NewSugarDecorator(coffee)

	fmt.Println("Description:", coffee.Description())
	fmt.Println("Cost:", coffee.Cost())
}
