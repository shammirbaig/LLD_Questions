package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

//
// ========================================
// USER
// ========================================
//

type User struct {
	ID   string
	Name string
}

//
// ========================================
// MESSAGE STATE PATTERN
// ========================================
//
// Why State Pattern?
// - Message lifecycle transitions must be controlled.
// - Prevent invalid state changes.
// - Avoid large if/switch blocks.
//

type MessageState interface {
	Name() string
	MarkDelivered(m *Message) error
	MarkRead(m *Message) error
}

type SentState struct{}

func (SentState) Name() string { return "Sent" }

func (SentState) MarkDelivered(m *Message) error {
	m.state = DeliveredState{}
	return nil
}

func (SentState) MarkRead(m *Message) error {
	return errors.New("cannot mark as read before delivered")
}

type DeliveredState struct{}

func (DeliveredState) Name() string { return "Delivered" }

func (DeliveredState) MarkDelivered(m *Message) error {
	return errors.New("already delivered")
}

func (DeliveredState) MarkRead(m *Message) error {
	m.state = ReadState{}
	return nil
}

type ReadState struct{}

func (ReadState) Name() string { return "Read" }

func (ReadState) MarkDelivered(m *Message) error {
	return errors.New("already read")
}

func (ReadState) MarkRead(m *Message) error {
	return errors.New("already read")
}

//
// ========================================
// MESSAGE ENTITY
// ========================================
//

type Message struct {
	ID        string
	Sender    *User
	Content   string
	Timestamp time.Time

	state MessageState
	mu    sync.Mutex
}

func NewMessage(id string, sender *User, content string) *Message {
	return &Message{
		ID:        id,
		Sender:    sender,
		Content:   content,
		Timestamp: time.Now(),
		state:     SentState{},
	}
}

func (m *Message) GetStatus() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.Name()
}

func (m *Message) MarkDelivered() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.MarkDelivered(m)
}

func (m *Message) MarkRead() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.MarkRead(m)
}

//
// ========================================
// OBSERVER PATTERN
// ========================================
//
// Why Observer?
// - When message sent, notify participants.
// - Decouple delivery mechanism from chat.
//

type ChatObserver interface {
	OnMessage(chatID string, message *Message)
}

type NotificationService struct{}

func (NotificationService) OnMessage(chatID string, message *Message) {
	fmt.Printf("Notification: Chat %s new message from %s\n",
		chatID, message.Sender.Name)
}

//
// ========================================
// COMPOSITE PATTERN FOR CHAT
// ========================================
//
// Why Composite?
// - 1:1 chat and Group chat should behave uniformly.
// - Both implement Chat interface.
//

type Chat interface {
	GetID() string
	AddParticipant(user *User)
	SendMessage(sender *User, content string) (*Message, error)
	GetMessages() []*Message
	AddObserver(o ChatObserver)
}

//
// BaseChat contains shared behavior
//

type BaseChat struct {
	ID           string
	participants map[string]*User
	messages     []*Message
	observers    []ChatObserver

	mu sync.RWMutex
}

func (b *BaseChat) GetID() string {
	return b.ID
}

func (b *BaseChat) AddParticipant(user *User) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.participants[user.ID] = user
}

func (b *BaseChat) GetMessages() []*Message {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.messages
}

func (b *BaseChat) AddObserver(o ChatObserver) {
	b.observers = append(b.observers, o)
}

func (b *BaseChat) notify(message *Message) {
	for _, o := range b.observers {
		o.OnMessage(b.ID, message)
	}
}

func (b *BaseChat) SendMessage(sender *User, content string) (*Message, error) {

	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.participants[sender.ID]; !exists {
		return nil, errors.New("user not in chat")
	}

	msg := NewMessage(fmt.Sprintf("%d", time.Now().UnixNano()), sender, content)
	b.messages = append(b.messages, msg)

	b.notify(msg)

	return msg, nil
}

//
// PrivateChat (1:1)
//

type PrivateChat struct {
	BaseChat
}

func NewPrivateChat(id string, user1, user2 *User) *PrivateChat {
	chat := &PrivateChat{
		BaseChat{
			ID:           id,
			participants: make(map[string]*User),
		},
	}
	chat.AddParticipant(user1)
	chat.AddParticipant(user2)
	return chat
}

//
// GroupChat
//

type GroupChat struct {
	BaseChat
}

func NewGroupChat(id string) *GroupChat {
	return &GroupChat{
		BaseChat{
			ID:           id,
			participants: make(map[string]*User),
		},
	}
}

//
// ========================================
// CHAT SERVICE (Service Layer)
// ========================================
//
// Why Service Layer?
// - Central management of chats.
// - Thread-safe access.
// - Keeps orchestration separate.
//

type ChatService struct {
	chats map[string]Chat
	mu    sync.RWMutex
}

func NewChatService() *ChatService {
	return &ChatService{
		chats: make(map[string]Chat),
	}
}

func (s *ChatService) CreatePrivateChat(id string, u1, u2 *User) Chat {
	chat := NewPrivateChat(id, u1, u2)
	chat.AddObserver(NotificationService{})

	s.mu.Lock()
	s.chats[id] = chat
	s.mu.Unlock()

	return chat
}

func (s *ChatService) CreateGroupChat(id string) Chat {
	chat := NewGroupChat(id)
	chat.AddObserver(NotificationService{})

	s.mu.Lock()
	s.chats[id] = chat
	s.mu.Unlock()

	return chat
}

func (s *ChatService) GetChat(id string) (Chat, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	chat, exists := s.chats[id]
	if !exists {
		return nil, errors.New("chat not found")
	}
	return chat, nil
}

//
// ========================================
// MAIN
// ========================================
//

func main() {

	service := NewChatService()

	alice := &User{ID: "u1", Name: "Alice"}
	bob := &User{ID: "u2", Name: "Bob"}

	chat := service.CreatePrivateChat("chat1", alice, bob)

	msg, _ := chat.SendMessage(alice, "Hello Bob!")

	msg.MarkDelivered()
	msg.MarkRead()

	fmt.Println("Message Status:", msg.GetStatus())
}
