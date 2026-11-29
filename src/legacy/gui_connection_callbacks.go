package legacy

import "github.com/opennox/opennox/v1/client"

var (
	NoxGameShowConnection4AA270   func() int
	ConnectionOutStart4AA450      func() int
	ConnectionOutDone4AA490       func() int
	UpdateDrawableAudioLoop45A9B0 func(source, listener *client.Drawable)
)

func callConnectionAnimation(proc func() int) int32 {
	if proc == nil {
		return 0
	}
	return int32(proc())
}
