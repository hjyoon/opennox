package opennox

import (
	"time"

	"github.com/opennox/libs/env"
	"github.com/opennox/libs/platform"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

func platformTicks() uint64 {
	if env.IsE2EVirtualTime() {
		return uint64(platform.Ticks())
	}
	return uint64(platform.Ticks() / time.Millisecond)
}

type gameFrameClock struct {
	anchorMillis_62F1C8 uint64
	anchorFrame_62F1D0  uint32
	drawSuppressed      bool
}

// ResetFrameClock_416D40 reads the clock before the live frame and clears
// the suppression bit. GAME.EXE PE32 file offset 0x16D40.
func (s *Server) ResetFrameClock_416D40() {
	s.frameClock.anchorMillis_62F1C8 = platformTicks()
	s.frameClock.anchorFrame_62F1D0 = s.Frame()
	s.setFrameDrawSuppressed(false)
}

func (s *Server) setFrameDrawSuppressed(suppressed bool) {
	if s != nil && s != noxServer {
		s.frameClock.drawSuppressed = suppressed
		return
	}
	if suppressed {
		noxflags.SetEngine(noxflags.EnginePause)
	} else {
		noxflags.UnsetEngine(noxflags.EnginePause)
	}
}

func (s *Server) frameDrawSuppressed() bool {
	if s != nil && s != noxServer {
		return s.frameClock.drawSuppressed
	}
	return noxflags.HasEngine(noxflags.EnginePause)
}

// frameOnSchedule_416D70 decides whether to draw from a binary32 frame
// deadline in seconds and a signed low-DWORD elapsed clock.
func (s *Server) frameOnSchedule_416D70() bool {
	const frameSeconds_594498 = float32(0x1.111112p-5)
	const millisToSeconds_58308C = float32(0x1.0624dep-10)
	frames := s.Frame() - s.frameClock.anchorFrame_62F1D0
	deadline := legacycrt.Float32TowardZero(legacycrt.Mul53TowardZero(float64(frames), float64(frameSeconds_594498)))
	elapsed := int32(platformTicks() - s.frameClock.anchorMillis_62F1C8)
	seconds := legacycrt.Mul53TowardZero(float64(elapsed), float64(millisToSeconds_58308C))
	return seconds <= float64(deadline)
}

// frameWait_416DD0 calculates the signed DWORD checked before the original
// sleep call. The frame difference is unsigned even when the frame wraps.
func (s *Server) frameWait_416DD0() time.Duration {
	const frameMillis_59449C = float32(0x1.0aaaa8p+5)
	frames := s.Frame() - s.frameClock.anchorFrame_62F1D0
	millis := legacycrt.Mul53TowardZero(float64(frames), float64(frameMillis_59449C))
	deadline := legacycrt.TruncateSignedQWORDLow(millis)
	elapsed := int32(platformTicks() - s.frameClock.anchorMillis_62F1C8)
	return time.Duration(deadline-elapsed) * time.Millisecond
}
