package digester

import "biogas/internal/store"

func digesterStamp() string {
	return store.NowStamp()
}
