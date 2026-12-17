package legacy

import (
	"image"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func TestClientSpellGesture49BBFFUsesLiveSpellAfterAudio(t *testing.T) {
	progress := clientSpellGestureProgress_712964()
	flashFrames := clientPhonemeFlashFrames_6E0128()
	icon := memmap.PtrUint32(0x587000, phonemeIconIndices_5AEEF8+4*uintptr(spell.PhonIN))
	oldProgress, oldFrames, oldIcon, oldNode := *progress, *flashFrames, *icon, clientGestureNode_712968
	oldClock, oldSound, oldVoice := gameFrameHook, ClientPlaySoundSpecial, phonemeSoundServices_4FE1C0
	t.Cleanup(func() {
		*progress, *flashFrames, *icon, clientGestureNode_712968 = oldProgress, oldFrames, oldIcon, oldNode
		gameFrameHook, ClientPlaySoundSpecial, phonemeSoundServices_4FE1C0 = oldClock, oldSound, oldVoice
	})
	*progress = clientSpellGestureProgress{spellID: 7, nextPhonemeFrame: 100}
	*flashFrames = [8]uint32{}
	*icon = 2
	root, leaf := &server.PhonemeLeaf{}, &server.PhonemeLeaf{SpellID: 9}
	root.Children[spell.PhonIN] = leaf
	clientGestureNode_712968 = root
	phonemeSoundServices_4FE1C0 = func() phonemeSoundRuntime_4FE1C0 {
		return phonemeSoundRuntime_4FE1C0{classByCode: func(uint32, bool) object.Class { return 0 }}
	}
	frame := uint32(100)
	gameFrameHook = func() uint32 { return frame }
	calls := 0
	ClientPlaySoundSpecial = func(id sound.ID, volume int) {
		calls++
		if id != sound.SoundSpellPhonemeUpRight || volume != 100 {
			t.Errorf("phoneme audio = %v at %d", id, volume)
		}
		progress.spellID = 9
		frame = 101
	}

	advanceClientSpellPhoneme_49BBFF(progress, spell.PhonIN)
	if calls != 1 || progress.spellID != 0 || clientGestureNode_712968 != leaf {
		t.Fatalf("completion read stale gesture state: calls=%d spell=%d node=%p", calls, progress.spellID, clientGestureNode_712968)
	}
	if flashFrames[2] != 101 || progress.nextPhonemeFrame != 104 || progress.phonemeIndex != 1 {
		t.Fatalf("gesture timing = flash %d next %d index %d", flashFrames[2], progress.nextPhonemeFrame, progress.phonemeIndex)
	}
}

func TestClientSpellGesture49BBFFFinishesEmptyGesture(t *testing.T) {
	progress := clientSpellGestureProgress_712964()
	flashFrames := clientPhonemeFlashFrames_6E0128()
	icon := memmap.PtrUint32(0x587000, phonemeIconIndices_5AEEF8+4*uintptr(spell.PhonEnd))
	oldProgress, oldFrames, oldIcon, oldNode := *progress, *flashFrames, *icon, clientGestureNode_712968
	oldClock, oldSound, oldVoice := gameFrameHook, ClientPlaySoundSpecial, phonemeSoundServices_4FE1C0
	t.Cleanup(func() {
		*progress, *flashFrames, *icon, clientGestureNode_712968 = oldProgress, oldFrames, oldIcon, oldNode
		gameFrameHook, ClientPlaySoundSpecial, phonemeSoundServices_4FE1C0 = oldClock, oldSound, oldVoice
	})
	*progress = clientSpellGestureProgress{spellID: byte(spell.SPELL_ANCHOR), nextPhonemeFrame: 100}
	*flashFrames = [8]uint32{}
	*icon = 1 // Original table entry for the terminator at 005AEF08.
	clientGestureNode_712968 = &server.PhonemeLeaf{SpellID: int32(spell.SPELL_ANCHOR)}
	gameFrameHook = func() uint32 { return 100 }
	phonemeSoundServices_4FE1C0 = func() phonemeSoundRuntime_4FE1C0 {
		return phonemeSoundRuntime_4FE1C0{classByCode: func(uint32, bool) object.Class { return 0 }}
	}
	var sounds int
	ClientPlaySoundSpecial = func(id sound.ID, volume int) {
		if id != 0 || volume != 100 {
			t.Fatalf("terminator audio = %v at %d", id, volume)
		}
		sounds++
	}

	advanceClientSpellPhoneme_49BBFF(progress, spell.PhonEnd)
	if sounds != 1 || *flashFrames != [8]uint32{1: 100} {
		t.Fatalf("empty gesture audio/flash = %d/%v", sounds, *flashFrames)
	}
	if progress.spellID != 0 || progress.phonemeIndex != 1 || progress.nextPhonemeFrame != 103 || clientGestureNode_712968 != nil {
		t.Fatalf("empty gesture completion = %+v, node %p", progress, clientGestureNode_712968)
	}
}

type clientGestureDrawFixture struct {
	Render2
	draw func(*noxrender.Image, image.Point)
}

func (r clientGestureDrawFixture) DrawImageAt(icon *noxrender.Image, pos image.Point) {
	r.draw(icon, pos)
}

type clientGestureFixture struct {
	Client
	render Render2
}

func (c clientGestureFixture) R2() Render2 { return c.render }

func TestClientSpellGesture476E90DrawsLiveCanvasAndImages(t *testing.T) {
	flashFrames := clientPhonemeFlashFrames_6E0128()
	offsets := memmap.PtrT[[8][2]int32](0x587000, phonemeIconOffsets_5ABEA8)
	display := clientDisplayStorageNative
	oldFrames, oldOffsets, oldImages := *flashFrames, *offsets, clientGestureImages_6E0108
	oldWidth, oldHeight, oldClient, oldClock := display.width, display.height, GetClient, gameFrameHook
	t.Cleanup(func() {
		*flashFrames, *offsets, clientGestureImages_6E0108 = oldFrames, oldOffsets, oldImages
		display.width, display.height, GetClient, gameFrameHook = oldWidth, oldHeight, oldClient, oldClock
	})
	first, previous, replacement := new(noxrender.Image), new(noxrender.Image), new(noxrender.Image)
	clientGestureImages_6E0108 = [8]*noxrender.Image{first, previous}
	*flashFrames = [8]uint32{100, 100}
	*offsets = [8][2]int32{{1, 2}, {3, 4}}
	display.width, display.height = 640, 480
	gameFrameHook = func() uint32 { return 104 }

	type drawCall struct {
		icon *noxrender.Image
		pos  image.Point
	}
	var calls []drawCall
	GetClient = func() Client {
		return clientGestureFixture{render: clientGestureDrawFixture{draw: func(icon *noxrender.Image, pos image.Point) {
			calls = append(calls, drawCall{icon, pos})
			clientGestureImages_6E0108[1] = replacement
			display.width, display.height = 800, 600
		}}}
	}
	drawClientSpellGestureWindow_476E90(nil, nil)
	want := [2]drawCall{{first, image.Pt(305, 201)}, {replacement, image.Pt(387, 263)}}
	if len(calls) != len(want) || calls[0] != want[0] || calls[1] != want[1] {
		t.Fatalf("draw calls %v, want %v", calls, want)
	}
	if *flashFrames != [8]uint32{} {
		t.Fatalf("expired flashes remained active: %v", *flashFrames)
	}
}
