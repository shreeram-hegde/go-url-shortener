package model

import (
	"net/netip"
	"time"
)

type User struct {
	IP          netip.Addr
	WindowStart time.Time
	Counter     int32
}
