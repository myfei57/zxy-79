package stir

import "biogas/internal/store"

func stirStamp() string {
	return store.NowStamp()
}
