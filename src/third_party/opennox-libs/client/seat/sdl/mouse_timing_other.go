//go:build !darwin

package sdl

import (
	"time"

	"github.com/opennox/libs/client/seat"
)

func observeNativeMouse(func(seat.MouseButton, bool, time.Time, time.Time)) func() { return nil }
