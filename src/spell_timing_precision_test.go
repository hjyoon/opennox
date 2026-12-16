package opennox

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func newSpellBalanceTestServer(t *testing.T, gamedata string) *Server {
	t.Helper()
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Close)
	oldServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = oldServer })
	s.SetTickRate(30)
	dir, oldData := t.TempDir(), datapath.Data()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	if err := os.WriteFile(filepath.Join(dir, "gamedata.yml"), []byte(gamedata), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Balance.Read(); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestHarpoonUpdateOriginalDistanceAndTimer54F380(t *testing.T) {
	s := newSpellBalanceTestServer(t, `MaxHarpoonDistance: 89.99999999
MinHarpoonDistance: 0.99999999
MaxHarpoonFlightDistance: 90
MaxHarpoonExistence: 16777216
`)
	if !s.Objs.InitHigh(16) {
		t.Fatal("Harpoon object pool")
	}
	breakPackets := 0
	s.NetSendPacketXxx = func(_ int, packet []byte, _ *server.Object, _, _ int) int {
		if len(packet) == 7 && netmsg.Op(packet[0]) == netmsg.MSG_FX_DURATION_SPELL && packet[1] == 14 {
			breakPackets++
		}
		return 1
	}
	harpoon := &s.abilities.harpoon
	harpoon.maxTetherDistance = float32(math.NaN())
	target := &server.Object{WorldPosition: types.Ptf(100, 50)}
	owner := s.Objs.NewObject(&server.ObjectType{})
	owner.ObjClass, owner.ObjFlags = object.ClassPlayer, object.FlagActive
	owner.WorldPosition = types.Ptf(100, 100)
	player := &server.PlayerUpdateData{Player: new(server.Player)}
	owner.UpdateData = unsafe.Pointer(player)

	for _, tc := range []struct {
		name     string
		frame    uint32
		position types.Pointf
		attached bool
		breaks   bool
	}{
		{"flight at limit", 100, types.Ptf(190, 100), false, false},
		{"flight just beyond limit", 100, types.Ptf(190, 100.015625), false, true},
		{"tether at age 16777217", 16777218, types.Ptf(150, 100), true, true},
		{"tether motion just below one", 100, types.Ptf(150, 100), true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bolt := s.Objs.NewObject(&server.ObjectType{})
			bolt.ObjClass, bolt.ObjFlags = object.ClassMissile, object.FlagActive
			bolt.ObjOwner, bolt.WorldPosition = owner, tc.position
			bolt.UpdateData = unsafe.Pointer(&server.HarpoonBoltUpdateData{HomingTarget: target})
			player.HarpoonBolt, player.HarpoonTarget = bolt, nil
			player.HarpoonFirstReportFrame = 1
			player.HarpoonLastMotionCheckFrame = 1
			player.HarpoonSampledTargetX = math.Nextafter32(101, 100)
			player.HarpoonSampledTargetY = math.Nextafter32(50.00390625, 50)
			if tc.attached {
				player.HarpoonTarget = target
			}
			s.SetFrame(tc.frame)
			breakPackets = 0
			harpoon.Update(bolt)
			if tc.breaks {
				if player.HarpoonBolt != nil || player.HarpoonTarget != nil || breakPackets != 1 ||
					!bolt.ObjFlags.Has(object.FlagDestroyed) {
					t.Fatal("the original break must clear both links, queue deletion and send one rope removal")
				}
			} else if player.HarpoonBolt != bolt || breakPackets != 0 || bolt.ObjFlags.Has(object.FlagDestroyed) {
				t.Fatal("the original flight stays active at the limit")
			}
		})
	}
	if got := math.Float32bits(harpoon.maxTetherDistance); got != 0x42b3ffff {
		t.Errorf("cached max tether distance bits = %08x, want 42b3ffff", got)
	}
	if got := math.Float32bits(harpoon.minTetherDistance); got != 0x3f7fffff {
		t.Errorf("cached min tether distance bits = %08x, want 3f7fffff", got)
	}
}

func TestPixieReturnTimeoutTruncatesSecondsBeforeTicks53CD20(t *testing.T) {
	s := newSpellBalanceTestServer(t, "PixieReturnTimeout: 2.5\n")
	if !s.Objs.InitHigh(4) {
		t.Fatal("Pixie object pool")
	}
	timeout := memmap.PtrUint32(0x5D4594, pixieReturnTimeoutFramesOffset_833F0C)
	oldTimeout := *timeout
	*timeout = 0
	t.Cleanup(func() { *timeout = oldTimeout })
	pixie := s.Objs.NewObject(&server.ObjectType{})
	pixie.ObjClass, pixie.ObjFlags = object.ClassMissile, object.FlagActive
	pixie.UpdateData = unsafe.Pointer(&server.PixieUpdateData{ExpirationFrame: 1})
	s.SetFrame(10)
	updatePixie_53CD20(pixie)
	if *timeout != 60 || !pixie.ObjFlags.Has(object.FlagDestroyed) {
		t.Fatalf("Pixie timeout cache=%d want=60 expired=%t", *timeout, pixie.ObjFlags.Has(object.FlagDestroyed))
	}
}

func TestPlasmaSearchTimeoutUsesStoredBalance4FD785(t *testing.T) {
	s := newSpellBalanceTestServer(t, "PlasmaSearchTime: 16777219\n")
	s.spells.duration.Init(s)
	if !s.Spells.Dur.Init() {
		t.Fatal("Plasma duration pool")
	}
	t.Cleanup(s.Spells.Dur.Free)
	caster := &server.Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(100, 100)}
	s.SetFrame(100)
	result := s.SpellAccept4FD400(spell.SPELL_PLASMA, caster, caster, caster, &server.SpellAcceptArg{}, 1)
	record := s.Spells.Dur.SpellDurationFirst4FE930()
	if record == nil || result != 1 {
		t.Fatalf("Plasma cast result=%d duration=%p", result, record)
	}
	if got := record.ExpirationFrame - record.StartFrame; got != 16777218 {
		t.Errorf("Plasma search runs for %d frames, want 16777218", got)
	}
}
