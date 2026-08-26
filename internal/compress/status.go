package compress

import "biogas/internal/store"

func compressStamp() string {
	return store.NowStamp()
}
