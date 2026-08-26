package heat

import "biogas/internal/store"

func heatStamp() string {
	return store.NowStamp()
}
