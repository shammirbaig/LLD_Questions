package main

import (
	"context"
	"fmt"
	"sync"
)

///////////////////////////////////////////////////////////////
//////////////////////// 1️⃣ SINGLETON /////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Singleton

WHAT:
Ensures only one instance exists.

WHY:
Used for shared resources like:
- Logger
- Config manager
- DB connection pool

WHEN TO USE:
- Exactly one global instance required.

WHEN NOT TO USE:
- If you need multiple instances.
- If it hurts testability.
*/

type Logger struct{}

var loggerInstance *Logger
var once sync.Once

func GetLogger() *Logger {
	once.Do(func() {
		loggerInstance = &Logger{}
	})
	return loggerInstance
}

func (l *Logger) Log(msg string) {
	fmt.Println("[LOG]:", msg)
}

///////////////////////////////////////////////////////////////
//////////////////////// 2️⃣ STRATEGY //////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Strategy

WHAT:
Encapsulates interchangeable algorithms.

WHY:
Avoid large if-else.
Allow runtime behavior switching.

USE CASE:
Payment processing (Card, UPI, Wallet)

WHEN NOT TO USE:
- Only one algorithm exists.
*/

type PaymentProcessor interface {
	Process(ctx context.Context, amount float64) error
}

type CardProcessor struct{}

func (c *CardProcessor) Process(ctx context.Context, amount float64) error {
	fmt.Println("Processing Card:", amount)
	return nil
}

type UPIProcessor struct{}

func (u *UPIProcessor) Process(ctx context.Context, amount float64) error {
	fmt.Println("Processing UPI:", amount)
	return nil
}

///////////////////////////////////////////////////////////////
//////////////////////// 3️⃣ FACTORY ///////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Factory

WHAT:
Centralizes object creation.

WHY:
- Hide complex instantiation.
- Reduce coupling.
- Client shouldn't create concrete types.

WHEN NOT TO USE:
- Object creation is trivial.
*/

func PaymentFactory(method string) PaymentProcessor {
	switch method {
	case "CARD":
		return &CardProcessor{}
	case "UPI":
		return &UPIProcessor{}
	default:
		return nil
	}
}

///////////////////////////////////////////////////////////////
//////////////////////// 4️⃣ DECORATOR /////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Decorator

WHAT:
Dynamically adds behavior without modifying original object.

WHY:
- Avoid subclass explosion.
- Add logging, caching, metrics.

USE CASE:
Add logging to payment processor.

WHEN NOT TO USE:
- Behavior is fixed.
*/

type LoggingDecorator struct {
	processor PaymentProcessor
}

func (l *LoggingDecorator) Process(ctx context.Context, amount float64) error {
	fmt.Println("Logging before payment")
	err := l.processor.Process(ctx, amount)
	fmt.Println("Logging after payment")
	return err
}

///////////////////////////////////////////////////////////////
//////////////////////// 5️⃣ OBSERVER //////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Observer

WHAT:
One-to-many dependency.
When subject changes → notify observers.

WHY:
Decouple event publisher from subscribers.

USE CASE:
After successful payment:
- Send email
- Send SMS
- Update analytics

WHEN NOT TO USE:
- Only one consumer.
*/

type Observer interface {
	Update(msg string)
}

type EmailNotifier struct{}

func (e *EmailNotifier) Update(msg string) {
	fmt.Println("Email sent:", msg)
}

type SMSNotifier struct{}

func (s *SMSNotifier) Update(msg string) {
	fmt.Println("SMS sent:", msg)
}

type EventManager struct {
	observers []Observer
}

func (e *EventManager) Register(o Observer) {
	e.observers = append(e.observers, o)
}

func (e *EventManager) Notify(msg string) {
	for _, obs := range e.observers {
		obs.Update(msg)
	}
}

///////////////////////////////////////////////////////////////
//////////////////////// 6️⃣ STATE /////////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: State

WHAT:
Encapsulates behavior based on object's state.

WHY:
Avoid large if-else checking state.

USE CASE:
Order lifecycle:
CREATED → PAID → SHIPPED

WHEN NOT TO USE:
- Only 2 simple states.
*/

type OrderState interface {
	Next(o *Order)
	Status() string
}

type CreatedState struct{}

func (c *CreatedState) Next(o *Order) {
	o.state = &PaidState{}
}
func (c *CreatedState) Status() string { return "CREATED" }

type PaidState struct{}

func (p *PaidState) Next(o *Order) {
	o.state = &ShippedState{}
}
func (p *PaidState) Status() string { return "PAID" }

type ShippedState struct{}

func (s *ShippedState) Next(o *Order) {
	fmt.Println("Already shipped")
}
func (s *ShippedState) Status() string { return "SHIPPED" }

type Order struct {
	state OrderState
}

func NewOrder() *Order {
	return &Order{state: &CreatedState{}}
}

func (o *Order) Next() {
	o.state.Next(o)
}

func (o *Order) Status() string {
	return o.state.Status()
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {

	logger := GetLogger()
	logger.Log("Application started")

	// STRATEGY + FACTORY
	processor := PaymentFactory("CARD")

	// DECORATOR
	processor = &LoggingDecorator{processor: processor}

	ctx := context.Background()
	processor.Process(ctx, 1000)

	// OBSERVER
	eventManager := &EventManager{}
	eventManager.Register(&EmailNotifier{})
	eventManager.Register(&SMSNotifier{})

	eventManager.Notify("Payment Successful")

	// STATE
	order := NewOrder()
	fmt.Println("Order State:", order.Status())
	order.Next()
	fmt.Println("Order State:", order.Status())
	order.Next()
	fmt.Println("Order State:", order.Status())
}
