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
NOTIFICATION SERVICE - LOW LEVEL DESIGN

GOAL:
Send notifications via multiple channels:
- Email
- SMS
- Push

--------------------------------------------------------------

REQUIREMENTS:

1. Support multiple channels
2. Async sending (non-blocking API)
3. Retry mechanism on failure
4. Template support
5. Easily extensible
6. Thread-safe

--------------------------------------------------------------

DESIGN APPROACH:

Client → NotificationService → Queue → Worker → Channel

--------------------------------------------------------------

PATTERNS USED:

1. Strategy Pattern:
   NotificationSender interface allows adding new channels
   without modifying service logic.

2. Factory Pattern:
   Used to choose sender based on type.

3. Producer-Consumer:
   Channel-based queue for async processing.

4. Dependency Inversion:
   Service depends on abstraction (NotificationSender).

--------------------------------------------------------------
*/

////////////////////////////////////////////////////////////////
//////////////////////// ENUMS /////////////////////////////////
////////////////////////////////////////////////////////////////

type ChannelType string

const (
	EmailChannel ChannelType = "EMAIL"
	SMSChannel   ChannelType = "SMS"
	PushChannel  ChannelType = "PUSH"
)

////////////////////////////////////////////////////////////////
//////////////////////// NOTIFICATION MODEL ////////////////////
////////////////////////////////////////////////////////////////

/*
Notification represents a message request.

Extensible:
- Add priority
- Add metadata
- Add scheduled time
*/
type Notification struct {
	ID       string
	To       string
	Channel  ChannelType
	Template string
	Data     map[string]string
	Retries  int
}

////////////////////////////////////////////////////////////////
//////////////////////// SENDER INTERFACE //////////////////////
////////////////////////////////////////////////////////////////

/*
NotificationSender is Strategy interface.

Each channel implements this.
*/
type NotificationSender interface {
	Send(notification Notification) error
}

////////////////////////////////////////////////////////////////
//////////////////////// EMAIL SENDER //////////////////////////
////////////////////////////////////////////////////////////////

type EmailSender struct{}

func (e *EmailSender) Send(n Notification) error {
	fmt.Printf("[EMAIL] To: %s | Template: %s\n", n.To, n.Template)
	return nil
}

////////////////////////////////////////////////////////////////
//////////////////////// SMS SENDER ////////////////////////////
////////////////////////////////////////////////////////////////

type SMSSender struct{}

func (s *SMSSender) Send(n Notification) error {
	fmt.Printf("[SMS] To: %s | Template: %s\n", n.To, n.Template)
	return nil
}

////////////////////////////////////////////////////////////////
//////////////////////// PUSH SENDER ///////////////////////////
////////////////////////////////////////////////////////////////

type PushSender struct{}

func (p *PushSender) Send(n Notification) error {
	fmt.Printf("[PUSH] To: %s | Template: %s\n", n.To, n.Template)
	return nil
}

////////////////////////////////////////////////////////////////
//////////////////////// SENDER FACTORY ////////////////////////
////////////////////////////////////////////////////////////////

/*
Factory returns appropriate sender.

Open/Closed:
To add WhatsApp → just add new case.
*/
func GetSender(channel ChannelType) NotificationSender {
	switch channel {
	case EmailChannel:
		return &EmailSender{}
	case SMSChannel:
		return &SMSSender{}
	case PushChannel:
		return &PushSender{}
	default:
		return nil
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// NOTIFICATION SERVICE //////////////////
////////////////////////////////////////////////////////////////

type NotificationService struct {
	queue       chan Notification
	workerCount int
	maxRetries  int
	wg          sync.WaitGroup
}

/*
NewNotificationService initializes async workers.
*/
func NewNotificationService(workerCount int, maxRetries int) *NotificationService {

	ns := &NotificationService{
		queue:       make(chan Notification, 100),
		workerCount: workerCount,
		maxRetries:  maxRetries,
	}

	// Start worker goroutines
	for i := 0; i < workerCount; i++ {
		ns.wg.Add(1)
		go ns.worker()
	}

	return ns
}

////////////////////////////////////////////////////////////////
//////////////////////// WORKER ////////////////////////////////
////////////////////////////////////////////////////////////////

/*
Worker continuously processes notifications.

Implements retry mechanism.
*/
func (ns *NotificationService) worker() {
	defer ns.wg.Done()

	for notification := range ns.queue {

		sender := GetSender(notification.Channel)

		if sender == nil {
			fmt.Println("Invalid channel")
			continue
		}

		err := sender.Send(notification)

		if err != nil && notification.Retries < ns.maxRetries {

			notification.Retries++
			fmt.Printf("Retrying notification %s\n", notification.ID)

			time.Sleep(1 * time.Second)
			ns.queue <- notification
		}
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// SEND METHOD ///////////////////////////
////////////////////////////////////////////////////////////////

/*
Send pushes notification into queue.

Non-blocking unless queue full.
*/
func (ns *NotificationService) Send(notification Notification) {
	ns.queue <- notification
}

////////////////////////////////////////////////////////////////
//////////////////////// SHUTDOWN //////////////////////////////
////////////////////////////////////////////////////////////////

/*
Graceful shutdown.

1. Close queue
2. Wait for workers to finish
*/
func (ns *NotificationService) Shutdown() {
	close(ns.queue)
	ns.wg.Wait()
}

////////////////////////////////////////////////////////////////
//////////////////////// MAIN //////////////////////////////////
////////////////////////////////////////////////////////////////

func main() {

	service := NewNotificationService(3, 3)

	service.Send(Notification{
		ID:       "1",
		To:       "user@example.com",
		Channel:  EmailChannel,
		Template: "WelcomeTemplate",
		Data:     map[string]string{"name": "John"},
	})

	service.Send(Notification{
		ID:       "2",
		To:       "9999999999",
		Channel:  SMSChannel,
		Template: "OTPTemplate",
		Data:     map[string]string{"otp": "1234"},
	})

	service.Send(Notification{
		ID:       "3",
		To:       "device_token",
		Channel:  PushChannel,
		Template: "AlertTemplate",
		Data:     map[string]string{"message": "Low balance"},
	})

	time.Sleep(2 * time.Second)

	service.Shutdown()
}
