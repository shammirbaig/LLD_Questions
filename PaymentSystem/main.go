package main

import (
	"context"
	"fmt"
)

///////////////////////////////////////////////////////////////
//////////////////////// STRATEGY PATTERN //////////////////////
///////////////////////////////////////////////////////////////

/*
WHY STRATEGY?

We use Strategy pattern when:
- We have multiple interchangeable behaviors (algorithms).
- We want to switch behavior at runtime.
- We want to follow Open/Closed principle (add new method without modifying existing logic).

Problem without Strategy:
- We would write large if-else or switch statements.
- Adding new payment method would modify existing code.
- Violates Open/Closed Principle.

Here:
Each payment method is a different "algorithm" of processing payment.
*/

// Strategy interface
type PaymentProcessor interface {
	Process(ctx context.Context, amount float64) error
}

///////////////////////////////////////////////////////////////
//////////////////////// CONCRETE STRATEGIES ///////////////////
///////////////////////////////////////////////////////////////

type CardProcessor struct{}

func (c *CardProcessor) Process(ctx context.Context, amount float64) error {
	fmt.Println("Processing Card Payment:", amount)
	return nil
}

type UPIProcessor struct{}

func (u *UPIProcessor) Process(ctx context.Context, amount float64) error {
	fmt.Println("Processing UPI Payment:", amount)
	return nil
}

type CryptoProcessor struct{}

func (c *CryptoProcessor) Process(ctx context.Context, amount float64) error {
	fmt.Println("Processing Crypto Payment:", amount)
	return nil
}

///////////////////////////////////////////////////////////////
//////////////////////// FACTORY PATTERN //////////////////////
///////////////////////////////////////////////////////////////

/*
WHY FACTORY?

We use Factory pattern when:
- Object creation logic should be centralized.
- Client should not know which concrete struct is being instantiated.
- We want to decouple client from concrete implementations.

Problem without Factory:
Client would do:
    processor := &CardProcessor{}
This tightly couples client to concrete types.

If constructor becomes complex later (configs, API keys, validation),
client code will break.

Factory hides object creation.
*/

type PaymentMethod string

const (
	Card   PaymentMethod = "CARD"
	UPI    PaymentMethod = "UPI"
	Crypto PaymentMethod = "CRYPTO"
)

// Factory function creates correct Strategy
func PaymentProcessorFactory(method PaymentMethod) (PaymentProcessor, error) {
	switch method {
	case Card:
		return &CardProcessor{}, nil
	case UPI:
		return &UPIProcessor{}, nil
	case Crypto:
		return &CryptoProcessor{}, nil
	default:
		return nil, fmt.Errorf("unsupported payment method")
	}
}

///////////////////////////////////////////////////////////////
//////////////////////// PAYMENT SERVICE //////////////////////
///////////////////////////////////////////////////////////////

/*
PaymentService uses Strategy.
It does NOT care which processor is used.
It only calls .Process().

Factory is used before Strategy is executed.

Flow:
Factory → returns Strategy → Strategy executes behavior
*/

type PaymentService struct{}

func (s *PaymentService) Pay(ctx context.Context, method PaymentMethod, amount float64) error {

	// FACTORY decides which Strategy to create
	processor, err := PaymentProcessorFactory(method)
	if err != nil {
		return err
	}

	// STRATEGY executes dynamic behavior
	return processor.Process(ctx, amount)
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {

	service := &PaymentService{}
	ctx := context.Background()

	// Client does NOT know which concrete struct is used.
	// It only passes method type.
	service.Pay(ctx, Card, 1000)
	service.Pay(ctx, UPI, 500)
	service.Pay(ctx, Crypto, 2000)
}
