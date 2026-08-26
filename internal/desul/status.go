package desul

import "biogas/internal/store"

func desulStamp() string {
	return store.NowStamp()
}
