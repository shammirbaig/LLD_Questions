package main

import (
	"fmt"
	"sync"
	"time"
)

////////////////////////////////////////////////////////////////
//////////////////////// DESIGN OVERVIEW ///////////////////////
////////////////////////////////////////////////////////////////

/*
PUB-SUB SYSTEM (Low Level Design)

GOAL:
Implement a thread-safe in-memory PubSub system.

FEATURES:
1. Multiple topics
2. Multiple subscribers per topic
3. Asynchronous message delivery
4. Thread-safe
5. Non-blocking publishing

------------------------------------------------------------

CORE COMPONENTS:

Publisher → Topic → Subscribers

------------------------------------------------------------

DESIGN DECISIONS:

1. Topic-based routing:
   Messages are published to a topic.
   Only subscribers of that topic receive messages.

2. Each Subscriber has:
   - Unique ID
   - Channel to receive messages
   - Background goroutine to process messages

3. Broker:
   - Central registry of topics
   - Responsible for managing subscribers

4. Concurrency Control:
   - sync.RWMutex for topic map
   - Each subscriber has its own channel
   - Publish is non-blocking using select default

5. Extensibility:
   - Can replace in-memory delivery with Kafka
   - Can persist messages
   - Can add retry logic
   - Can add durable subscribers

------------------------------------------------------------
*/

////////////////////////////////////////////////////////////////
//////////////////////// MESSAGE ///////////////////////////////
////////////////////////////////////////////////////////////////

/*
Message represents a published event.

Extensible:
- Add timestamp
- Add metadata
- Add partition key
*/
type Message struct {
	Topic string
	Data  interface{}
	Time  time.Time
}

////////////////////////////////////////////////////////////////
//////////////////////// SUBSCRIBER ////////////////////////////
////////////////////////////////////////////////////////////////

/*
Subscriber represents a consumer of messages.

Each subscriber has:
- ID
- Channel for receiving messages
- Handler function
*/
type Subscriber struct {
	ID      string
	msgChan chan Message
	handler func(Message)
}

/*
NewSubscriber creates subscriber and
starts background worker to process messages.
*/
func NewSubscriber(id string, handler func(Message)) *Subscriber {
	s := &Subscriber{
		ID:      id,
		msgChan: make(chan Message, 10), // buffered for async processing
		handler: handler,
	}

	// Start background listener
	go s.listen()

	return s
}

/*
listen continuously reads from channel
and processes messages.

Each subscriber processes messages independently.
*/
func (s *Subscriber) listen() {
	for msg := range s.msgChan {
		s.handler(msg)
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// TOPIC /////////////////////////////////
////////////////////////////////////////////////////////////////

/*
Topic maintains a list of subscribers.

Uses RWMutex:
- RLock for publishing
- Lock for subscribe/unsubscribe
*/
type Topic struct {
	name        string
	subscribers map[string]*Subscriber
	mu          sync.RWMutex
}

/*
NewTopic creates a topic.
*/
func NewTopic(name string) *Topic {
	return &Topic{
		name:        name,
		subscribers: make(map[string]*Subscriber),
	}
}

/*
AddSubscriber registers subscriber to topic.
*/
func (t *Topic) AddSubscriber(s *Subscriber) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.subscribers[s.ID] = s
}

/*
RemoveSubscriber removes subscriber.
*/
func (t *Topic) RemoveSubscriber(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	delete(t.subscribers, id)
}

/*
Publish sends message to all subscribers.

Important:
We use RLock because we are only reading subscribers.

Non-blocking publish:
If subscriber channel is full, we drop the message.
(Production systems may retry or persist instead.)
*/
func (t *Topic) Publish(msg Message) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	for _, sub := range t.subscribers {

		select {
		case sub.msgChan <- msg:
			// Message delivered
		default:
			// Subscriber is slow → drop message
			fmt.Printf("Dropping message for subscriber %s\n", sub.ID)
		}
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// BROKER ////////////////////////////////
////////////////////////////////////////////////////////////////

/*
Broker manages all topics.

Acts as entry point for:
- Publishing
- Subscribing
- Topic management
*/
type Broker struct {
	topics map[string]*Topic
	mu     sync.RWMutex
}

/*
NewBroker initializes broker.
*/
func NewBroker() *Broker {
	return &Broker{
		topics: make(map[string]*Topic),
	}
}

/*
CreateTopic adds new topic.
*/
func (b *Broker) CreateTopic(name string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.topics[name]; !exists {
		b.topics[name] = NewTopic(name)
	}
}

/*
Subscribe adds subscriber to a topic.
*/
func (b *Broker) Subscribe(topicName string, sub *Subscriber) {
	b.mu.RLock()
	topic, exists := b.topics[topicName]
	b.mu.RUnlock()

	if !exists {
		return
	}

	topic.AddSubscriber(sub)
}

/*
Publish message to topic.
*/
func (b *Broker) Publish(topicName string, data interface{}) {

	b.mu.RLock()
	topic, exists := b.topics[topicName]
	b.mu.RUnlock()

	if !exists {
		fmt.Println("Topic not found")
		return
	}

	msg := Message{
		Topic: topicName,
		Data:  data,
		Time:  time.Now(),
	}

	topic.Publish(msg)
}

////////////////////////////////////////////////////////////////
//////////////////////// MAIN //////////////////////////////////
////////////////////////////////////////////////////////////////

func main() {

	broker := NewBroker()

	// Create topics
	broker.CreateTopic("orders")
	broker.CreateTopic("payments")

	// Create subscribers
	sub1 := NewSubscriber("sub1", func(msg Message) {
		fmt.Printf("[sub1] Received on %s: %v\n", msg.Topic, msg.Data)
	})

	sub2 := NewSubscriber("sub2", func(msg Message) {
		fmt.Printf("[sub2] Received on %s: %v\n", msg.Topic, msg.Data)
	})

	// Subscribe to topics
	broker.Subscribe("orders", sub1)
	broker.Subscribe("orders", sub2)
	broker.Subscribe("payments", sub2)

	// Publish messages
	broker.Publish("orders", "Order Created")
	broker.Publish("payments", "Payment Completed")

	time.Sleep(1 * time.Second)
}
