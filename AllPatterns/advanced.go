package main

import "fmt"

///////////////////////////////////////////////////////////////
//////////////////////// 1️⃣ BUILDER ///////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Builder

WHAT:
Construct complex object step-by-step.

WHY:
Avoid constructors with too many parameters.

WHEN TO USE:
- Object has many optional fields.

WHEN NOT TO USE:
- Object is simple.
*/

type User struct {
	Name  string
	Age   int
	Email string
}

type UserBuilder struct {
	user *User
}

func NewUserBuilder(name string) *UserBuilder {
	return &UserBuilder{user: &User{Name: name}}
}

func (b *UserBuilder) WithAge(age int) *UserBuilder {
	b.user.Age = age
	return b
}

func (b *UserBuilder) WithEmail(email string) *UserBuilder {
	b.user.Email = email
	return b
}

func (b *UserBuilder) Build() *User {
	return b.user
}

///////////////////////////////////////////////////////////////
//////////////////////// 2️⃣ ADAPTER ///////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Adapter

WHAT:
Makes incompatible interfaces work together.

USE CASE:
Wrapping third-party payment gateway.
*/

type Payment interface {
	Pay(amount int)
}

type ThirdPartyGateway struct{}

func (t *ThirdPartyGateway) MakePayment(amount int) {
	fmt.Println("Third-party payment:", amount)
}

// Adapter
type PaymentAdapter struct {
	gateway *ThirdPartyGateway
}

func (p *PaymentAdapter) Pay(amount int) {
	p.gateway.MakePayment(amount)
}

///////////////////////////////////////////////////////////////
//////////////////// 3️⃣ TEMPLATE METHOD //////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Template Method

WHAT:
Defines skeleton of algorithm.
Subclasses implement steps.

USE CASE:
Payment processing workflow.
*/

type PaymentFlow interface {
	Validate()
	Process()
	Notify()
}

func ExecuteFlow(flow PaymentFlow) {
	flow.Validate()
	flow.Process()
	flow.Notify()
}

type CardPayment struct{}

func (c *CardPayment) Validate() { fmt.Println("Validating Card") }
func (c *CardPayment) Process()  { fmt.Println("Processing Card") }
func (c *CardPayment) Notify()   { fmt.Println("Notifying User") }

///////////////////////////////////////////////////////////////
//////////////// 4️⃣ CHAIN OF RESPONSIBILITY //////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Chain of Responsibility

WHAT:
Pass request along chain until handled.

USE CASE:
ATM note dispensing.
*/

type Handler interface {
	SetNext(Handler)
	Handle(amount int)
}

type Note1000 struct {
	next Handler
}

func (n *Note1000) SetNext(h Handler) {
	n.next = h
}

func (n *Note1000) Handle(amount int) {
	if amount >= 1000 {
		fmt.Println("Dispensing 1000")
		amount -= 1000
	}
	if n.next != nil {
		n.next.Handle(amount)
	}
}

type Note500 struct {
	next Handler
}

func (n *Note500) SetNext(h Handler) {
	n.next = h
}

func (n *Note500) Handle(amount int) {
	if amount >= 500 {
		fmt.Println("Dispensing 500")
		amount -= 500
	}
	if n.next != nil {
		n.next.Handle(amount)
	}
}

///////////////////////////////////////////////////////////////
//////////////////////// 5️⃣ COMMAND ///////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Command

WHAT:
Encapsulates request as object.

USE CASE:
Remote control, Undo/Redo.
*/

type Command interface {
	Execute()
}

type Light struct{}

func (l *Light) On() {
	fmt.Println("Light ON")
}

type LightOnCommand struct {
	light *Light
}

func (c *LightOnCommand) Execute() {
	c.light.On()
}

///////////////////////////////////////////////////////////////
//////////////////////// 6️⃣ PROXY /////////////////////////////
///////////////////////////////////////////////////////////////

/*
PATTERN: Proxy

WHAT:
Controls access to another object.

USE CASE:
Lazy loading heavy object.
*/

type Image interface {
	Display()
}

type RealImage struct{}

func (r *RealImage) Display() {
	fmt.Println("Loading heavy image")
}

type ImageProxy struct {
	real *RealImage
}

func (p *ImageProxy) Display() {
	if p.real == nil {
		fmt.Println("Lazy initializing real image...")
		p.real = &RealImage{}
	}
	p.real.Display()
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {

	fmt.Println("---- BUILDER ----")
	user := NewUserBuilder("Shammir").
		WithAge(25).
		WithEmail("abc@gmail.com").
		Build()
	fmt.Println(user)

	fmt.Println("\n---- ADAPTER ----")
	gateway := &ThirdPartyGateway{}
	payment := &PaymentAdapter{gateway: gateway}
	payment.Pay(500)

	fmt.Println("\n---- TEMPLATE METHOD ----")
	card := &CardPayment{}
	ExecuteFlow(card)

	fmt.Println("\n---- CHAIN OF RESPONSIBILITY ----")
	n1000 := &Note1000{}
	n500 := &Note500{}
	n1000.SetNext(n500)
	n1000.Handle(1500)

	fmt.Println("\n---- COMMAND ----")
	light := &Light{}
	cmd := &LightOnCommand{light: light}
	cmd.Execute()

	fmt.Println("\n---- PROXY ----")
	proxy := &ImageProxy{}
	proxy.Display()
}
