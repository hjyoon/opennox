package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMonsterDrawSoundUsesOriginalCStringLookup535CD0(t *testing.T) {
	var monster MonsterUpdateData
	typ := ObjectType{
		class:          object.ClassMonster,
		UpdateData:     unsafe.Pointer(&monster),
		UpdateDataSize: unsafe.Sizeof(monster),
	}
	draw := things.MonsterDraw{Anims: []things.MonsterAnimation{{
		Type:  things.MonsterAnimIdle,
		Sound: "bUtToNpReSs\x00unused",
	}}}
	if err := typ.parseDraw_535CD0(draw); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { alloc.Free(monster.AnimationTable) })
	if got := sound.ID(monster.AnimationTable[things.MonsterAnimIdle].soundID); got != sound.SoundButtonPress {
		t.Fatalf("sound = %v, want %v", got, sound.SoundButtonPress)
	}
}
