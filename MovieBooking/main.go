package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

//
// ============================================
// SEAT ENTITY
// ============================================
//

type SeatStatus int

const (
	Available SeatStatus = iota
	Held
	Booked
)

type Seat struct {
	ID        string
	Price     float64
	Status    SeatStatus
	HoldUntil time.Time
	mu        sync.Mutex
}

//
// ============================================
// SHOW
// ============================================
//

type Show struct {
	ID    string
	Seats map[string]*Seat
}

func NewShow(id string, count int) *Show {
	seats := make(map[string]*Seat)
	for i := 1; i <= count; i++ {
		id := fmt.Sprintf("S%d", i)
		seats[id] = &Seat{
			ID:     id,
			Price:  200,
			Status: Available,
		}
	}
	return &Show{ID: id, Seats: seats}
}

//
// ============================================
// BOOKING STATE PATTERN
// ============================================
//

type BookingState interface {
	Name() string
	Confirm(b *Booking) error
	Cancel(b *Booking) error
}

type PaymentPendingState struct{}

func (PaymentPendingState) Name() string { return "PaymentPending" }
func (PaymentPendingState) Confirm(b *Booking) error {
	b.state = ConfirmedState{}
	return nil
}
func (PaymentPendingState) Cancel(b *Booking) error {
	b.state = CancelledState{}
	return nil
}

type ConfirmedState struct{}

func (ConfirmedState) Name() string { return "Confirmed" }
func (ConfirmedState) Confirm(b *Booking) error {
	return errors.New("already confirmed")
}
func (ConfirmedState) Cancel(b *Booking) error {
	return errors.New("cannot cancel confirmed booking")
}

type CancelledState struct{}

func (CancelledState) Name() string { return "Cancelled" }
func (CancelledState) Confirm(b *Booking) error {
	return errors.New("cannot confirm cancelled booking")
}
func (CancelledState) Cancel(b *Booking) error {
	return errors.New("already cancelled")
}

//
// ============================================
// BOOKING
// ============================================
//

type Booking struct {
	ID     string
	ShowID string
	UserID string
	Seats  []*Seat

	state BookingState
	mu    sync.Mutex
}

func NewBooking(id, showID, userID string, seats []*Seat) *Booking {
	return &Booking{
		ID:     id,
		ShowID: showID,
		UserID: userID,
		Seats:  seats,
		state:  PaymentPendingState{},
	}
}

func (b *Booking) Confirm() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state.Confirm(b)
}

func (b *Booking) Cancel() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state.Cancel(b)
}

func (b *Booking) Status() string {
	return b.state.Name()
}

//
// ============================================
// PAYMENT STRATEGY PATTERN
// ============================================
//
// Why Strategy?
// - Multiple payment methods
// - Runtime selection
// - Avoid if-else chain
//

type PaymentStrategy interface {
	Pay(userID string, amount float64) bool
}

type UPIPayment struct{}

func (UPIPayment) Pay(userID string, amount float64) bool {
	fmt.Println("Processing UPI payment")
	return true
}

type CardPayment struct{}

func (CardPayment) Pay(userID string, amount float64) bool {
	fmt.Println("Processing Card payment")
	return true
}

type CryptoPayment struct{}

func (CryptoPayment) Pay(userID string, amount float64) bool {
	fmt.Println("Processing Crypto payment")
	return true
}

//
// ============================================
// PAYMENT FACTORY
// ============================================
//
// Why Factory?
// - Centralized creation
// - Decouple booking service from concrete types
//

func PaymentFactory(method string) (PaymentStrategy, error) {
	switch method {
	case "upi":
		return UPIPayment{}, nil
	case "card":
		return CardPayment{}, nil
	case "crypto":
		return CryptoPayment{}, nil
	default:
		return nil, errors.New("invalid payment method")
	}
}

//
// ============================================
// BOOKING SERVICE
// ============================================
//

type BookingService struct {
	shows map[string]*Show
	mu    sync.RWMutex
}

func NewBookingService() *BookingService {
	service := &BookingService{
		shows: make(map[string]*Show),
	}
	go service.startExpiryWorker()
	return service
}

func (s *BookingService) AddShow(show *Show) {
	s.mu.Lock()
	s.shows[show.ID] = show
	s.mu.Unlock()
}

//
// Step 1: Hold seats
//

func (s *BookingService) CreateBooking(showID, userID string, seatIDs []string) (*Booking, error) {

	s.mu.RLock()
	show := s.shows[showID]
	s.mu.RUnlock()

	if show == nil {
		return nil, errors.New("show not found")
	}

	var seats []*Seat

	for _, id := range seatIDs {
		seat := show.Seats[id]

		seat.mu.Lock()
		if seat.Status != Available {
			seat.mu.Unlock()
			return nil, errors.New("seat not available")
		}

		seat.Status = Held
		seat.HoldUntil = time.Now().Add(2 * time.Minute)
		seats = append(seats, seat)
		seat.mu.Unlock()
	}

	booking := NewBooking(
		fmt.Sprintf("B-%d", time.Now().UnixNano()),
		showID,
		userID,
		seats,
	)

	return booking, nil
}

//
// Step 2: Confirm after payment
//

func (s *BookingService) ConfirmBooking(b *Booking, method string) error {

	total := 0.0
	for _, seat := range b.Seats {
		total += seat.Price
	}

	strategy, err := PaymentFactory(method)
	if err != nil {
		s.releaseSeats(b)
		b.Cancel()
		return err
	}

	success := strategy.Pay(b.UserID, total)
	if !success {
		s.releaseSeats(b)
		b.Cancel()
		return errors.New("payment failed")
	}

	for _, seat := range b.Seats {
		seat.mu.Lock()
		seat.Status = Booked
		seat.mu.Unlock()
	}

	b.Confirm()
	return nil
}

//
// Release seats
//

func (s *BookingService) releaseSeats(b *Booking) {
	for _, seat := range b.Seats {
		seat.mu.Lock()
		seat.Status = Available
		seat.mu.Unlock()
	}
}

//
// Expiry Worker
//

func (s *BookingService) startExpiryWorker() {
	ticker := time.NewTicker(30 * time.Second)
	for range ticker.C {
		s.mu.RLock()
		for _, show := range s.shows {
			for _, seat := range show.Seats {
				seat.mu.Lock()
				if seat.Status == Held && time.Now().After(seat.HoldUntil) {
					seat.Status = Available
				}
				seat.mu.Unlock()
			}
		}
		s.mu.RUnlock()
	}
}

//
// ============================================
// MAIN
// ============================================
//

func main() {

	service := NewBookingService()

	show := NewShow("show1", 5)
	service.AddShow(show)

	booking, err := service.CreateBooking("show1", "user1", []string{"S1", "S2"})
	if err != nil {
		fmt.Println("Booking failed:", err)
		return
	}

	err = service.ConfirmBooking(booking, "upi")
	if err != nil {
		fmt.Println("Payment failed:", err)
		return
	}

	fmt.Println("Booking ID:", booking.ID)
	fmt.Println("Booking Status:", booking.Status())
}
