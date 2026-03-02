package main

import (
	"fmt"
	"math"
	"sync"
	"time"
)

//
// ==========================
// ENUMS
// ==========================
//

type Direction int

const (
	Up Direction = iota
	Down
	Idle
)

//
// ==========================
// REQUEST
// ==========================
//

type Request struct {
	Floor     int
	Direction Direction
}

//
// ==========================
// ELEVATOR STATE (State Pattern)
// ==========================
//

type ElevatorState interface {
	Name() string
}

type IdleState struct{}
type MovingUpState struct{}
type MovingDownState struct{}

func (IdleState) Name() string       { return "Idle" }
func (MovingUpState) Name() string   { return "MovingUp" }
func (MovingDownState) Name() string { return "MovingDown" }

//
// ==========================
// ELEVATOR
// ==========================
//

type Elevator struct {
	ID           int
	currentFloor int
	direction    Direction
	state        ElevatorState

	requestChan chan Request
	stopChan    chan struct{}

	mu sync.Mutex
}

func NewElevator(id int, startFloor int) *Elevator {
	e := &Elevator{
		ID:           id,
		currentFloor: startFloor,
		direction:    Idle,
		state:        IdleState{},
		requestChan:  make(chan Request, 10),
		stopChan:     make(chan struct{}),
	}

	go e.run()
	return e
}

func (e *Elevator) run() {
	for {
		select {
		case req := <-e.requestChan:
			e.handleRequest(req)

		case <-e.stopChan:
			return
		}
	}
}

func (e *Elevator) handleRequest(req Request) {

	e.mu.Lock()
	target := req.Floor
	e.mu.Unlock()

	for {
		e.mu.Lock()

		if e.currentFloor == target {
			fmt.Printf("Elevator %d reached floor %d\n", e.ID, target)
			e.direction = Idle
			e.state = IdleState{}
			e.mu.Unlock()
			time.Sleep(1 * time.Second) // simulate door open
			return
		}

		if e.currentFloor < target {
			e.direction = Up
			e.state = MovingUpState{}
			e.currentFloor++
		} else {
			e.direction = Down
			e.state = MovingDownState{}
			e.currentFloor--
		}

		fmt.Printf("Elevator %d at floor %d (%s)\n",
			e.ID,
			e.currentFloor,
			e.state.Name(),
		)

		e.mu.Unlock()

		time.Sleep(500 * time.Millisecond) // simulate movement
	}
}

func (e *Elevator) AddRequest(req Request) {
	e.requestChan <- req
}

func (e *Elevator) GetCurrentFloor() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.currentFloor
}

func (e *Elevator) GetDirection() Direction {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.direction
}

//
// ==========================
// SCHEDULER (Strategy Pattern)
// ==========================
//

type Scheduler interface {
	SelectElevator(elevators []*Elevator, req Request) *Elevator
}

type NearestElevatorStrategy struct{}

func (NearestElevatorStrategy) SelectElevator(elevators []*Elevator, req Request) *Elevator {

	var best *Elevator
	minDistance := math.MaxInt

	for _, e := range elevators {
		distance := abs(e.GetCurrentFloor() - req.Floor)

		if distance < minDistance {
			minDistance = distance
			best = e
		}
	}

	return best
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

//
// ==========================
// ELEVATOR SYSTEM
// ==========================
//

type ElevatorSystem struct {
	elevators []*Elevator
	scheduler Scheduler
}

func NewElevatorSystem(numElevators int, scheduler Scheduler) *ElevatorSystem {

	system := &ElevatorSystem{
		scheduler: scheduler,
	}

	for i := 0; i < numElevators; i++ {
		system.elevators = append(system.elevators, NewElevator(i+1, 0))
	}

	return system
}

func (es *ElevatorSystem) ExternalRequest(floor int, dir Direction) {
	req := Request{
		Floor:     floor,
		Direction: dir,
	}

	elevator := es.scheduler.SelectElevator(es.elevators, req)
	fmt.Printf("Assigning Elevator %d to floor %d\n", elevator.ID, floor)
	elevator.AddRequest(req)
}

//
// ==========================
// MAIN
// ==========================
//

func main() {

	scheduler := NearestElevatorStrategy{}
	system := NewElevatorSystem(3, scheduler)

	system.ExternalRequest(8, Up)
	system.ExternalRequest(2, Down)
	system.ExternalRequest(5, Up)

	time.Sleep(10 * time.Second)
}
