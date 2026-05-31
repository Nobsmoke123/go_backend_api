package events

import "log"

type Handler func(Event)

type EventBus struct {
	handlers map[string][]Handler
}

type EventBusInterface interface {
	Subscribe(eventType string, handler Handler)
	Publish(event Event)
}

func NewEventBus() *EventBus {
	return &EventBus{
		handlers: make(map[string][]Handler),
	}
}

func (b *EventBus) Subscribe(eventType string, handler Handler) {
	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

func (b *EventBus) Publish(event Event) {
	handlers := b.handlers[event.Type]

	for _, handler := range handlers {
		// Run each event handler independently.
		go handler(event)
	}
}

func WelcomeEmailHandler(event Event) {
	email := event.Payload["email"]
	log.Printf("Sending welcome email %v", email)
}

func AuditHandler(event Event) {
	log.Printf("Recording audit for event %s", event.Type)
}

func AnalyticsHandler(event Event) {
	log.Printf("Tracking registration event for email %s", event.Payload["email"])
}
