package event

import (
	"errors"
	"sync"
)

type Event struct {
	Topic  string `json:"topic"`
	Target string `json:"target"`
	Detail string `json:"detail"`
}

type Handler func(Event)

type subscription struct {
	id int
	h  Handler
}

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]subscription
	nextID   int
}

func New() *Bus {
	return &Bus{handlers: make(map[string][]subscription)}
}

func (b *Bus) Subscribe(topic string, h Handler) (func(), error) {
	if topic == "" || h == nil {
		return nil, errors.New("topic and handler are required")
	}
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.handlers[topic] = append(b.handlers[topic], subscription{id: id, h: h})
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		handlers := b.handlers[topic]
		for i, item := range handlers {
			if item.id == id {
				b.handlers[topic] = append(handlers[:i], handlers[i+1:]...)
				break
			}
		}
		b.mu.Unlock()
	}, nil
}

func (b *Bus) Publish(ev Event) {
	b.mu.RLock()
	items := append([]subscription(nil), b.handlers[ev.Topic]...)
	b.mu.RUnlock()
	for _, item := range items {
		item.h(ev)
	}
}
