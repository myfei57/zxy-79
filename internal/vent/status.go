package vent

import "biogas/internal/store"

func ventStamp() string {
	return store.NowStamp()
}
