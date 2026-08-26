package gas

import "biogas/internal/store"

func gasStamp() string {
	return store.NowStamp()
}
