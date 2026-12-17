package things

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/opennox/libs/player"
)

func TestServerDrawUsesOriginalAnimationCStringTokens(t *testing.T) {
	// The archive stores the STAT and END section tags in reverse byte order.
	readDraw := func(kind, payload string) (Draw, error) {
		sizeStart := (len(kind) + 1 + 7) &^ 7
		data := make([]byte, sizeStart, sizeStart+8+len(payload))
		data[0] = byte(len(kind))
		copy(data[1:], kind)
		data = binary.LittleEndian.AppendUint64(data, uint64(len(payload)))
		data = append(data, payload...)
		return NewReader(bytes.NewReader(data)).ReadServerThingDraw()
	}
	t.Run("monster playback", func(t *testing.T) {
		draw, err := readDraw("MonsterDraw", "TATS\x08\x12ButtonPress\x00unused\x01\x00\x00\xfe\x09Loop\x00note DNE")
		if err != nil {
			t.Fatal(err)
		}
		animations := draw.(MonsterDraw).Anims
		if len(animations) != 1 || animations[0].Kind != AnimationLoop || animations[0].FrameDelay != 254 {
			t.Fatalf("monster animations = %+v", animations)
		}
	})
	t.Run("player animation name", func(t *testing.T) {
		draw, err := readDraw("PlayerDraw", "TATS\x09IDLE\x00note\x80\xff\x07OneShot DNE")
		if err != nil {
			t.Fatal(err)
		}
		animations := draw.(PlayerDraw).Anims
		if idle := animations[player.AnimIdle]; idle == nil || idle.FramesPerDir != 128 || idle.FrameDelay != 255 {
			t.Fatalf("no original IDLE timing in %v", animations)
		}
	})
	t.Run("unknown player animation name", func(t *testing.T) {
		_, err := readDraw("PlayerDraw", "TATS\x11UnlistedAnimation\x04\x07\x04Loop DNE")
		if err == nil || !strings.Contains(err.Error(), "UnlistedAnimation") {
			t.Fatalf("server draw accepted the unknown animation: %v", err)
		}
	})
}
