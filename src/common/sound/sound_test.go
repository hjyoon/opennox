package sound

import (
	"math"
	"strconv"
	"testing"
)

func TestSoundIDFormatting(t *testing.T) {
	for index, name := range soundNames {
		id := ID(index)
		if got := id.String(); got != name {
			t.Errorf("String(%d) = %q, want %q", index, got, name)
		}
		goName := "sound.Sound" + name
		if id == SoundNone {
			goName = "sound.SoundNone"
		}
		if got := id.GoString(); got != goName {
			t.Errorf("GoString(%d) = %q, want %q", index, got, goName)
		}
	}

	for _, id := range []ID{math.MinInt, -1, ID(len(soundNames)), 65535, math.MaxInt} {
		want := "sound.ID(" + strconv.Itoa(int(id)) + ")"
		if got := id.String(); got != want {
			t.Errorf("String(%d) = %q, want %q", int(id), got, want)
		}
		if got := id.GoString(); got != want {
			t.Errorf("GoString(%d) = %q, want %q", int(id), got, want)
		}
	}
}
