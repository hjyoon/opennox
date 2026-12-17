package things

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"strings"
	"testing"

	"github.com/opennox/libs/player"
)

func drawArchiveReaderForTest(kind string, payload []byte) *Reader {
	sizeStart := (len(kind) + 1 + 7) &^ 7
	data := make([]byte, sizeStart, sizeStart+8+len(payload))
	data[0] = byte(len(kind))
	copy(data[1:], kind)
	data = binary.LittleEndian.AppendUint64(data, uint64(len(payload)))
	data = append(data, payload...)
	return NewReader(bytes.NewReader(data))
}

func TestClientDrawAndImagePlaybackNames(t *testing.T) {
	payload := append([]byte{1, 7, 9}, "Loop\x00note"...)
	payload = binary.LittleEndian.AppendUint32(payload, 31)
	draw, err := drawArchiveReaderForTest("AnimateDraw", payload).readThingDraw(false)
	if err != nil {
		t.Errorf("DRAW loop token: %v", err)
	} else if animation := draw.(AnimateDraw).Anim; animation.Kind != AnimationLoop || animation.FrameDelay != 7 ||
		len(animation.Frames) != 1 || animation.Frames[0].BagIndex != 31 {
		t.Errorf("DRAW loop animation = %+v", animation)
	}
	payload = append([]byte{0, 9, 5}, "Other"...)
	draw, err = drawArchiveReaderForTest("AnimateDraw", payload).readThingDraw(false)
	if err != nil {
		t.Errorf("DRAW unknown token: %v", err)
	} else if kind := draw.(AnimateDraw).Anim.Kind; kind != AnimationOneShot {
		t.Errorf("DRAW unknown playback = %v, want OneShot", kind)
	}

	image, err := NewReader(strings.NewReader("\x03row\x02\x00\x07\x09Loop\x00note")).readImage()
	if err != nil {
		t.Errorf("IMAG loop token: %v", err)
	} else if image.Ani.Kind != AnimationLoop || image.Ani.FrameDelay != 7 {
		t.Errorf("IMAG loop animation = %+v", image.Ani)
	}
	for _, token := range []string{"Other", "Random"} {
		wire := append([]byte("\x03row\x02\x00\x07"), byte(len(token)))
		wire = append(wire, token...)
		if _, err := NewReader(bytes.NewReader(wire)).readImage(); err == nil {
			t.Errorf("IMAG accepted playback %q", token)
		}
	}
	var kind AnimationKind
	if err := json.Unmarshal([]byte(`"Loop\u0000note"`), &kind); err == nil {
		t.Error("JSON accepted a playback name with embedded NUL")
	}
}

func TestServerDrawUsesOriginalAnimationCStringTokens(t *testing.T) {
	// The archive stores the STAT and END section tags in reverse byte order.
	readDraw := func(kind, payload string) (Draw, error) {
		return drawArchiveReaderForTest(kind, []byte(payload)).ReadServerThingDraw()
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

func TestClientPlayerDrawUsesOriginalNames(t *testing.T) {
	wire := "TATS\x09IDLE\x00note\x00\x07\x04LoopUQES\x0aNAKED\x00note DNE"
	draw, err := drawArchiveReaderForTest("PlayerDraw", []byte(wire)).readThingDraw(false)
	if err != nil {
		t.Fatal(err)
	}
	animation := draw.(PlayerDraw).Anims[player.AnimIdle]
	if animation == nil || animation.FrameDelay != 7 {
		t.Fatalf("missing original IDLE state: %+v", draw)
	}
	if _, ok := animation.Parts[player.AnimPart("NAKED")]; !ok {
		t.Fatalf("missing original NAKED part: %+v", animation.Parts)
	}
	if _, err := drawArchiveReaderForTest("PlayerDraw", []byte("UQES\x05NAKED DNE")).readThingDraw(false); err == nil {
		t.Fatal("player draw accepted an equipment part before its animation state")
	}
}
