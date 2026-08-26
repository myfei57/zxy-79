package feed

import "biogas/internal/store"

func newID() string {
	return store.NewID()
}

func feedStamp() string {
	return store.NowStamp()
}
