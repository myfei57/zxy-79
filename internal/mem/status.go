package mem

import "biogas/internal/store"

func memStamp() string {
	return store.NowStamp()
}
