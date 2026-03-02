package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

///////////////////////////////////////////////////////////////
//////////////////////// ENUMS /////////////////////////////////
///////////////////////////////////////////////////////////////

type SeatStatus string
type BookingStatus string
type PaymentMethod string

const (
	Available SeatStatus = "AVAILABLE"
	Locked    SeatStatus = "LOCKED"
	Booked    SeatStatus = "BOOKED"

	Pending   BookingStatus = "PENDING"
	Confirmed BookingStatus = "CONFIRMED"
	Cancelled BookingStatus = "CANCELLED"

	Card   PaymentMethod = "CARD"
	UPI    PaymentMethod = "UPI"
	Wallet PaymentMethod = "WALLET"
)

///////////////////////////////////////////////////////////////
//////////////////////// SEAT /////////////////////////////////
///////////////////////////////////////////////////////////////

type Seat struct {
	ID       string
	Price    float64
	Status   SeatStatus
	LockedBy string
	mu       sync.Mutex
}

func (s *Seat) Lock(userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Status != Available {
		return errors.New("seat not available")
	}
	s.Status = Locked
	s.LockedBy = userID
	return nil
}

func (s *Seat) Release() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Status = Available
	s.LockedBy = ""
}

func (s *Seat) Confirm(userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Status != Locked || s.LockedBy != userID {
		return errors.New("seat not locked by user")
	}
	s.Status = Booked
	return nil
}

///////////////////////////////////////////////////////////////
//////////////////////// SHOW /////////////////////////////////
///////////////////////////////////////////////////////////////

type Show struct {
	ID    string
	Seats map[string]*Seat
}

///////////////////////////////////////////////////////////////
//////////////////////// PAYMENT STRATEGY //////////////////////
///////////////////////////////////////////////////////////////

/*
WHY STRATEGY?

Payment logic varies:
- Card gateway
- UPI gateway
- Wallet balance deduction

We encapsulate payment logic.
*/

type PaymentProcessor interface {
	Process(ctx context.Context, amount float64) error
}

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

type WalletProcessor struct{}

func (w *WalletProcessor) Process(ctx context.Context, amount float64) error {
	fmt.Println("Processing Wallet Payment:", amount)
	return errors.New("wallet balance low") // simulate failure
}

///////////////////////////////////////////////////////////////
//////////////////////// PAYMENT FACTORY //////////////////////
///////////////////////////////////////////////////////////////

func PaymentFactory(method PaymentMethod) PaymentProcessor {
	switch method {
	case Card:
		return &CardProcessor{}
	case UPI:
		return &UPIProcessor{}
	case Wallet:
		return &WalletProcessor{}
	default:
		return nil
	}
}

///////////////////////////////////////////////////////////////
//////////////////////// BOOKING ///////////////////////////////
///////////////////////////////////////////////////////////////

type Booking struct {
	ID     string
	UserID string
	ShowID string
	Seats  []*Seat
	Total  float64
	Status BookingStatus
}

///////////////////////////////////////////////////////////////
//////////////////////// BOOKING SERVICE //////////////////////
///////////////////////////////////////////////////////////////

type BookingService struct{}

func (b *BookingService) BookWithPayment(
	ctx context.Context,
	userID string,
	show *Show,
	seatIDs []string,
	method PaymentMethod,
) (*Booking, error) {

	var seats []*Seat
	total := 0.0

	// Step 1: Lock seats
	for _, id := range seatIDs {
		seat := show.Seats[id]
		err := seat.Lock(userID)
		if err != nil {
			return nil, err
		}
		seats = append(seats, seat)
		total += seat.Price
	}

	// Step 2: Create PENDING booking
	booking := &Booking{
		ID:     fmt.Sprintf("BKG-%d", time.Now().UnixNano()),
		UserID: userID,
		ShowID: show.ID,
		Seats:  seats,
		Total:  total,
		Status: Pending,
	}

	// Step 3: Process payment
	processor := PaymentFactory(method)
	if processor == nil {
		return nil, errors.New("invalid payment method")
	}

	err := processor.Process(ctx, total)
	if err != nil {
		// Step 4A: Payment failed → release seats
		for _, seat := range seats {
			seat.Release()
		}
		booking.Status = Cancelled
		return nil, errors.New("payment failed")
	}

	// Step 4B: Payment success → confirm seats
	for _, seat := range seats {
		seat.Confirm(userID)
	}

	booking.Status = Confirmed
	return booking, nil
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {

	show := &Show{
		ID:    "SHOW1",
		Seats: make(map[string]*Seat),
	}

	for i := 1; i <= 5; i++ {
		id := fmt.Sprintf("S%d", i)
		show.Seats[id] = &Seat{
			ID:     id,
			Price:  200,
			Status: Available,
		}
	}

	service := &BookingService{}
	ctx := context.Background()

	// Try Wallet payment (will fail)
	booking, err := service.BookWithPayment(ctx, "User1", show,
		[]string{"S1", "S2"}, Wallet)

	if err != nil {
		fmt.Println("Booking failed:", err)
	} else {
		fmt.Println("Booking success:", booking.ID)
	}
}
