package audit

import (
	"biogas/internal/event"
	"biogas/internal/store"
)

type Entry struct {
	ID     string `json:"id"`
	Topic  string `json:"topic"`
	Target string `json:"target"`
	Detail string `json:"detail"`
	At     string `json:"at"`
}

func NewEntry(ev event.Event) Entry {
	return Entry{
		ID:     store.NewID(),
		Topic:  ev.Topic,
		Target: ev.Target,
		Detail: ev.Detail,
		At:     store.NowStamp(),
	}
}
