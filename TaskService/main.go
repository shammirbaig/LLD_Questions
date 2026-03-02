package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

//
// ==============================
// USER ENTITY
// ==============================
//

type User struct {
	ID   string
	Name string
}

//
// ==============================
// TASK STATE PATTERN
// ==============================
//
// Why State Pattern?
// - Task behavior changes based on status
// - Prevent invalid transitions
// - Avoid switch/case or if-else explosion
//

type TaskState interface {
	Name() string
	MoveToInProgress(t *Task) error
	MoveToDone(t *Task) error
	MoveToBlocked(t *Task) error
}

//
// Concrete States
//

type ToDoState struct{}

func (ToDoState) Name() string { return "ToDo" }

func (ToDoState) MoveToInProgress(t *Task) error {
	t.state = InProgressState{}
	return nil
}

func (ToDoState) MoveToDone(t *Task) error {
	return errors.New("cannot move directly from ToDo to Done")
}

func (ToDoState) MoveToBlocked(t *Task) error {
	t.state = BlockedState{}
	return nil
}

type InProgressState struct{}

func (InProgressState) Name() string { return "InProgress" }

func (InProgressState) MoveToInProgress(t *Task) error {
	return errors.New("already in progress")
}

func (InProgressState) MoveToDone(t *Task) error {
	t.state = DoneState{}
	return nil
}

func (InProgressState) MoveToBlocked(t *Task) error {
	t.state = BlockedState{}
	return nil
}

type DoneState struct{}

func (DoneState) Name() string { return "Done" }

func (DoneState) MoveToInProgress(t *Task) error {
	return errors.New("cannot move from Done to InProgress")
}

func (DoneState) MoveToDone(t *Task) error {
	return errors.New("already done")
}

func (DoneState) MoveToBlocked(t *Task) error {
	return errors.New("cannot block completed task")
}

type BlockedState struct{}

func (BlockedState) Name() string { return "Blocked" }

func (BlockedState) MoveToInProgress(t *Task) error {
	t.state = InProgressState{}
	return nil
}

func (BlockedState) MoveToDone(t *Task) error {
	return errors.New("cannot complete blocked task")
}

func (BlockedState) MoveToBlocked(t *Task) error {
	return errors.New("already blocked")
}

//
// ==============================
// TASK ENTITY
// ==============================
//

type Task struct {
	ID          string
	Title       string
	Description string
	Assignee    *User
	CreatedAt   time.Time
	UpdatedAt   time.Time

	state TaskState
	mu    sync.Mutex
}

func NewTask(id, title, desc string) *Task {
	return &Task{
		ID:          id,
		Title:       title,
		Description: desc,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		state:       ToDoState{},
	}
}

func (t *Task) GetStatus() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state.Name()
}

func (t *Task) Assign(user *User) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.state.Name() == "Done" {
		return errors.New("cannot assign completed task")
	}

	t.Assignee = user
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Task) MoveToInProgress() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	err := t.state.MoveToInProgress(t)
	if err == nil {
		t.UpdatedAt = time.Now()
	}
	return err
}

func (t *Task) MoveToDone() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	err := t.state.MoveToDone(t)
	if err == nil {
		t.UpdatedAt = time.Now()
	}
	return err
}

func (t *Task) MoveToBlocked() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	err := t.state.MoveToBlocked(t)
	if err == nil {
		t.UpdatedAt = time.Now()
	}
	return err
}

//
// ==============================
// OBSERVER PATTERN (Notifications)
// ==============================
//
// Why Observer?
// - Task updates should notify subscribers
// - Decouples task logic from notification logic
//

type Observer interface {
	Notify(task *Task, event string)
}

type NotificationService struct{}

func (NotificationService) Notify(task *Task, event string) {
	fmt.Printf("Notification: Task %s changed: %s\n", task.ID, event)
}

//
// ==============================
// TASK SERVICE (Service Layer)
// ==============================
//
// Why Service Layer?
// - Business logic should not live in main()
// - Central orchestration
//

type TaskService struct {
	tasks     map[string]*Task
	observers []Observer
	mu        sync.RWMutex
}

func NewTaskService() *TaskService {
	return &TaskService{
		tasks: make(map[string]*Task),
	}
}

func (s *TaskService) AddObserver(o Observer) {
	s.observers = append(s.observers, o)
}

func (s *TaskService) notify(task *Task, event string) {
	for _, o := range s.observers {
		o.Notify(task, event)
	}
}

func (s *TaskService) CreateTask(id, title, desc string) *Task {
	task := NewTask(id, title, desc)

	s.mu.Lock()
	s.tasks[id] = task
	s.mu.Unlock()

	s.notify(task, "Created")
	return task
}

func (s *TaskService) GetTask(id string) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, errors.New("task not found")
	}
	return task, nil
}

//
// ==============================
// MAIN
// ==============================
//

func main() {

	service := NewTaskService()
	service.AddObserver(NotificationService{})

	user := &User{ID: "u1", Name: "Alice"}

	task := service.CreateTask("t1", "Design API", "Design task system")

	task.Assign(user)
	task.MoveToInProgress()
	task.MoveToDone()

	fmt.Println("Final Status:", task.GetStatus())
}
