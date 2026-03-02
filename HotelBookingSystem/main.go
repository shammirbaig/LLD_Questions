package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

///////////////////////////////////////////////////////////////
//////////////////////// ENUMS /////////////////////////////////
///////////////////////////////////////////////////////////////

type RoomType string

const (
	Standard RoomType = "STANDARD"
	Deluxe   RoomType = "DELUXE"
	Suite    RoomType = "SUITE"
)

///////////////////////////////////////////////////////////////
//////////////////////// ROOM FACTORY //////////////////////////
///////////////////////////////////////////////////////////////

/*
WHY FACTORY PATTERN?

Room creation logic may evolve:
- Different room types may have different base rates
- Additional attributes (view, amenities, etc.)
- Validation rules

Instead of creating rooms everywhere with:
    &Room{...}

We centralize object creation.

If tomorrow Suite has special config, only factory changes.
*/

type Room struct {
	ID       string
	Type     RoomType
	BaseRate float64
}

type RoomFactory struct{}

func (f *RoomFactory) CreateRoom(id string, rType RoomType) *Room {
	switch rType {
	case Standard:
		return &Room{ID: id, Type: rType, BaseRate: 2000}
	case Deluxe:
		return &Room{ID: id, Type: rType, BaseRate: 4000}
	case Suite:
		return &Room{ID: id, Type: rType, BaseRate: 8000}
	default:
		return nil
	}
}

///////////////////////////////////////////////////////////////
//////////////////////// PRICING STRATEGY //////////////////////
///////////////////////////////////////////////////////////////

/*
WHY STRATEGY PATTERN?

Pricing rules may vary:
- Weekend pricing
- Seasonal pricing
- Surge pricing
- Corporate discounts

Instead of:
if weekend { ... }
if season { ... }

We encapsulate pricing algorithm.

New pricing rule → add new strategy
No change in BookingService.
*/

type PricingStrategy interface {
	Calculate(room *Room, checkIn, checkOut time.Time) float64
}

// Default pricing
type DefaultPricing struct{}

func (d *DefaultPricing) Calculate(room *Room, checkIn, checkOut time.Time) float64 {
	days := int(checkOut.Sub(checkIn).Hours() / 24)
	return float64(days) * room.BaseRate
}

// Weekend pricing example
type WeekendPricing struct{}

func (w *WeekendPricing) Calculate(room *Room, checkIn, checkOut time.Time) float64 {
	days := int(checkOut.Sub(checkIn).Hours() / 24)
	total := 0.0
	for i := 0; i < days; i++ {
		day := checkIn.Add(time.Duration(i) * 24 * time.Hour)
		if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			total += room.BaseRate * 1.2 // 20% surge
		} else {
			total += room.BaseRate
		}
	}
	return total
}

///////////////////////////////////////////////////////////////
//////////////////////// BOOKING MODEL /////////////////////////
///////////////////////////////////////////////////////////////

type BookingStatus string

const (
	Confirmed BookingStatus = "CONFIRMED"
	Cancelled BookingStatus = "CANCELLED"
)

type Booking struct {
	ID        string
	UserID    string
	RoomID    string
	CheckIn   time.Time
	CheckOut  time.Time
	Status    BookingStatus
	TotalCost float64
}

///////////////////////////////////////////////////////////////
//////////////////////// REPOSITORY PATTERN ////////////////////
///////////////////////////////////////////////////////////////

/*
WHY REPOSITORY PATTERN?

We decouple storage logic from business logic.

BookingService should NOT care whether:
- Data is in memory
- Data is in DB
- Data is in Redis

If tomorrow we switch to PostgreSQL,
BookingService will not change.
*/

type BookingRepository interface {
	Add(booking Booking)
	GetByRoom(roomID string) []Booking
}

type InMemoryBookingRepo struct {
	mu       sync.Mutex
	bookings map[string][]Booking // roomID → bookings
}

func NewInMemoryBookingRepo() *InMemoryBookingRepo {
	return &InMemoryBookingRepo{
		bookings: make(map[string][]Booking),
	}
}

func (r *InMemoryBookingRepo) Add(booking Booking) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bookings[booking.RoomID] = append(r.bookings[booking.RoomID], booking)
}

func (r *InMemoryBookingRepo) GetByRoom(roomID string) []Booking {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.bookings[roomID]
}

///////////////////////////////////////////////////////////////
//////////////////////// INVENTORY SERVICE /////////////////////
///////////////////////////////////////////////////////////////

/*
Responsible for:
- Checking availability
- Preventing double booking
*/

type InventoryService struct {
	repo BookingRepository
}

func NewInventoryService(repo BookingRepository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (i *InventoryService) IsAvailable(roomID string, checkIn, checkOut time.Time) bool {
	bookings := i.repo.GetByRoom(roomID)

	for _, b := range bookings {
		if b.Status == Confirmed &&
			(checkIn.Before(b.CheckOut) && checkOut.After(b.CheckIn)) {
			return false
		}
	}
	return true
}

///////////////////////////////////////////////////////////////
//////////////////////// BOOKING SERVICE ///////////////////////
///////////////////////////////////////////////////////////////

type BookingService struct {
	repo        BookingRepository
	inventory   *InventoryService
	pricingAlgo PricingStrategy
}

func NewBookingService(repo BookingRepository,
	inventory *InventoryService,
	pricing PricingStrategy) *BookingService {

	return &BookingService{
		repo:        repo,
		inventory:   inventory,
		pricingAlgo: pricing,
	}
}

func (b *BookingService) BookRoom(userID string,
	room *Room,
	checkIn, checkOut time.Time) (*Booking, error) {

	if !b.inventory.IsAvailable(room.ID, checkIn, checkOut) {
		return nil, errors.New("room not available")
	}

	totalCost := b.pricingAlgo.Calculate(room, checkIn, checkOut)

	booking := Booking{
		ID:        fmt.Sprintf("BKG-%d", time.Now().UnixNano()),
		UserID:    userID,
		RoomID:    room.ID,
		CheckIn:   checkIn,
		CheckOut:  checkOut,
		Status:    Confirmed,
		TotalCost: totalCost,
	}

	b.repo.Add(booking)

	return &booking, nil
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {

	// Initialize components
	repo := NewInMemoryBookingRepo()
	inventory := NewInventoryService(repo)

	// Using WeekendPricing strategy
	pricing := &WeekendPricing{}

	service := NewBookingService(repo, inventory, pricing)

	// Create room via Factory
	roomFactory := &RoomFactory{}
	room := roomFactory.CreateRoom("R1", Deluxe)

	checkIn := time.Now()
	checkOut := checkIn.Add(3 * 24 * time.Hour)

	booking, err := service.BookRoom("User1", room, checkIn, checkOut)
	if err != nil {
		fmt.Println("Booking failed:", err)
		return
	}

	fmt.Println("Booking Success:", booking.ID)
	fmt.Println("Total Cost:", booking.TotalCost)
}
