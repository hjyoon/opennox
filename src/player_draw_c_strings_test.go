package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerDrawOriginalStateAndEquipmentNames_44B700(t *testing.T) {
	appendName := func(input []byte, name string) []byte {
		return append(append(input, byte(len(name))), name...)
	}
	wire := appendName([]byte("TATS"), "IDLE\x00note")
	wire = appendName(append(wire, 0, 7), "Loop")
	for _, part := range []string{"NAKED", server.PlayerArmorNames[0], server.PlayerWeaponNames[0]} {
		wire = appendName(append(wire, "UQES"...), part+"\x00note")
	}
	wire = append(wire, " DNE"...)
	raw, _ := alloc.CloneSlice(wire)
	file := binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw))
	defer file.Free()
	thing := &client.ObjectType{}
	if err := parsePlayerDraw_44B700(thing, file, "", nil); err != nil {
		t.Fatal(err)
	}
	defer legacy.Nox_xxx_draw_44C650_free_kind(thing.DrawData, 6)
	animation := &(*client.PlayerDrawData)(thing.DrawData).Anim[0]
	if animation.Base.FrameDelay != 7 || animation.Base.Kind != client.AnimLoop || len(file.Data()) != 0 {
		t.Fatalf("animation %+v, unread bytes %x", animation.Base, file.Data())
	}
	for _, part := range []*client.PlayerEquipAnimation{animation.Naked, animation.Armor[0], animation.Weapon[0]} {
		if part == nil || part.Frames[0] == nil || part.Frames[4] != nil || part.Frames[8] == nil {
			t.Fatalf("player part has incorrect facing data: %+v", part)
		}
	}
}
