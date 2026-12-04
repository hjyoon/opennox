package opennox

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func playerItemEnchantmentReportFixture4D99A7(t *testing.T) (*Server, *server.Object, *server.PlayerUpdateData, *server.Player) {
	t.Helper()
	old := noxflags.GetGame()
	noxflags.ResetGame()
	t.Cleanup(func() { noxflags.ResetGame(); noxflags.SetGame(old) })
	native := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(native.Close)
	unit, freeUnit := alloc.NewHigh(server.Object{})
	update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
	player, freePlayer := alloc.NewHigh(server.Player{})
	t.Cleanup(freeUnit)
	t.Cleanup(freeUpdate)
	t.Cleanup(freePlayer)
	unit.ObjClass, unit.UpdateData = object.ClassPlayer, unsafe.Pointer(update)
	update.Player = player
	if unsafe.Sizeof(uintptr(0)) == 8 {
		for _, ptr := range []unsafe.Pointer{unsafe.Pointer(unit), unsafe.Pointer(update), unsafe.Pointer(player)} {
			if uintptr(ptr) <= math.MaxUint32 {
				t.Fatal("item-enchantment report fixture must exceed 4 GiB")
			}
		}
	}
	return &Server{Server: native}, unit, update, player
}

func TestPlayerReportItemEnchantmentNative4D99A7AllBytePairs(t *testing.T) {
	s, unit, _, player := playerItemEnchantmentReportFixture4D99A7(t)
	player.PlayerInd = 31
	unit.PoisonLevel = 0xa7 // Independent +540 field must not supply the +440 report.
	unit.StatusTimer = 1000
	var packet []byte
	sends := 0
	s.Server.NetSendPacketXxx = func(index int, buf []byte, related *server.Object, remove, sequence int) int {
		if index != 31 || related != nil || remove != 1 || sequence != 0 {
			t.Fatal("item-enchantment report transport arguments")
		}
		sends++
		packet = append([]byte(nil), buf...)
		return math.MinInt32 // A failed send still acknowledges the live byte.
	}
	for previous := 0; previous < 256; previous++ {
		for current := 0; current < 256; current++ {
			player.EquipmentEnchantCache, unit.EquipmentEnchantFlags = byte(previous), 0x8abcde00|uint32(current)
			packet, sends = nil, 0
			s.playerReportSelfNative4D9900(unit)
			wantSends := 0
			var want []byte
			if previous != current {
				wantSends, want = 1, []byte{91, byte(current)}
			}
			if sends != wantSends || !reflect.DeepEqual(packet, want) || player.EquipmentEnchantCache != byte(current) ||
				unit.EquipmentEnchantFlags != 0x8abcde00|uint32(current) || unit.PoisonLevel != 0xa7 || unit.StatusTimer != 1000 {
				t.Fatalf("previous=%d current=%d sends=%d want=%d packet=%x want=%x cache=%d poison=%d timer=%d",
					previous, current, sends, wantSends, packet, want, player.EquipmentEnchantCache, unit.PoisonLevel, unit.StatusTimer)
			}
			packet, sends = nil, 0
			s.playerReportSelfNative4D9900(unit)
			if sends != 0 {
				t.Fatalf("unchanged item enchantment %d repeated packet=%x", current, packet)
			}
		}
	}
}

func TestPlayerReportItemEnchantmentNative4D99A7UnsignedRecipients(t *testing.T) {
	s, unit, _, player := playerItemEnchantmentReportFixture4D99A7(t)
	var packets [][]byte
	var recipient int
	s.Server.NetSendPacketXxx = func(index int, packet []byte, related *server.Object, remove, sequence int) int {
		if index != recipient || related != nil || remove != 1 || sequence != 0 {
			t.Fatalf("recipient=%d want=%d related=%p remove=%d sequence=%d", index, recipient, related, remove, sequence)
		}
		packets = append(packets, append([]byte(nil), packet...))
		return 0
	}
	for recipient = 0; recipient < 256; recipient++ {
		player.PlayerInd, player.EquipmentEnchantCache, unit.EquipmentEnchantFlags = byte(recipient), 0, 0xabcde7
		packets = nil
		s.playerReportSelfNative4D9900(unit)
		if !reflect.DeepEqual(packets, [][]byte{{91, 0xe7}}) || player.EquipmentEnchantCache != 0xe7 {
			t.Fatalf("recipient=%d packets=%x cache=%d", recipient, packets, player.EquipmentEnchantCache)
		}
	}
}

func TestPlayerReportItemEnchantmentNative4D99A7ReportsOnlyTheLowItemEnchantmentByte(t *testing.T) {
	s, unit, _, player := playerItemEnchantmentReportFixture4D99A7(t)
	var packets [][]byte
	s.Server.NetSendPacketXxx = func(index int, packet []byte, related *server.Object, remove, sequence int) int {
		packets = append(packets, append([]byte(nil), packet...))
		return 0
	}
	unit.PoisonLevel, unit.EquipmentEnchantFlags = 2, 0x12345600
	s.playerReportSelfNative4D9900(unit)
	if len(packets) != 0 || player.EquipmentEnchantCache != 0 {
		t.Fatalf("poison or high mask bits reported as item enchantment: packets=%x cache=%d", packets, player.EquipmentEnchantCache)
	}
	unit.EquipmentEnchantFlags = 0xffffffff
	s.playerReportSelfNative4D9900(unit)
	if !reflect.DeepEqual(packets, [][]byte{{91, 255}}) || player.EquipmentEnchantCache != 255 || unit.EquipmentEnchantFlags != 0xffffffff || unit.PoisonLevel != 2 {
		t.Fatalf("low byte report changed source: packets=%x cache=%d mask=%08x poison=%d", packets, player.EquipmentEnchantCache, unit.EquipmentEnchantFlags, unit.PoisonLevel)
	}
	packets = nil
	unit.EquipmentEnchantFlags = 0xaabbccff
	s.playerReportSelfNative4D9900(unit)
	if len(packets) != 0 || player.EquipmentEnchantCache != 255 {
		t.Fatal("unchanged low byte repeated after only high mask bits changed")
	}
}

func TestPlayerReportItemEnchantmentNative4D99A7CachedUpdateAndPostSendPlayerAndValue(t *testing.T) {
	s, unit, entry, before := playerItemEnchantmentReportFixture4D99A7(t)
	live, freeLive := alloc.NewHigh(server.PlayerUpdateData{})
	after, freeAfter := alloc.NewHigh(server.Player{})
	foreign, freeForeign := alloc.NewHigh(server.Player{})
	t.Cleanup(freeLive)
	t.Cleanup(freeAfter)
	t.Cleanup(freeForeign)
	live.Player = foreign
	before.PlayerInd, before.EquipmentEnchantCache, unit.EquipmentEnchantFlags = 31, 1, 2
	after.EquipmentEnchantCache, foreign.EquipmentEnchantCache = 88, 99
	var packets [][]byte
	s.Server.NetSendPacketXxx = func(index int, packet []byte, related *server.Object, remove, sequence int) int {
		if index != 31 || related != nil || remove != 1 || sequence != 0 {
			t.Fatal("pre-call recipient or transport changed")
		}
		packets = append(packets, append([]byte(nil), packet...))
		unit.UpdateData, entry.Player, unit.EquipmentEnchantFlags = unsafe.Pointer(live), after, 0xabcdf1
		return -1
	}
	s.playerReportSelfNative4D9900(unit)
	if !reflect.DeepEqual(packets, [][]byte{{91, 2}}) || before.EquipmentEnchantCache != 1 || after.EquipmentEnchantCache != 0xf1 || foreign.EquipmentEnchantCache != 99 {
		t.Fatalf("packets=%x before=%d after=%d foreign=%d", packets, before.EquipmentEnchantCache, after.EquipmentEnchantCache, foreign.EquipmentEnchantCache)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		for _, ptr := range []unsafe.Pointer{unsafe.Pointer(live), unsafe.Pointer(after), unsafe.Pointer(foreign)} {
			if uintptr(ptr) <= math.MaxUint32 {
				t.Fatal("callback-rebound item-enchantment pointers must exceed 4 GiB")
			}
		}
	}
}

func TestPlayerReportItemEnchantmentNative4D99A7ReloadsAfterGoldCallback(t *testing.T) {
	s, unit, entry, goldPlayer := playerItemEnchantmentReportFixture4D99A7(t)
	enchantmentPlayer, freeEnchantmentPlayer := alloc.NewHigh(server.Player{})
	t.Cleanup(freeEnchantmentPlayer)
	goldPlayer.PlayerInd, goldPlayer.GoldVal, goldPlayer.ReportedGold = 31, 37, 12
	enchantmentPlayer.PlayerInd, enchantmentPlayer.EquipmentEnchantCache, unit.EquipmentEnchantFlags = 128, 3, 2
	var packets [][]byte
	s.Server.NetSendPacketXxx = func(index int, packet []byte, related *server.Object, remove, sequence int) int {
		if related != nil || remove != 1 || sequence != 0 {
			t.Fatal("transport arguments")
		}
		packets = append(packets, append([]byte(nil), packet...))
		switch len(packets) {
		case 1:
			if index != 31 {
				t.Fatal("gold recipient changed")
			}
			entry.Player, unit.EquipmentEnchantFlags = enchantmentPlayer, 4
		case 2:
			if index != 128 {
				t.Fatal("item-enchantment recipient was not reloaded after gold callback")
			}
		default:
			t.Fatalf("unexpected packet=%x", packet)
		}
		return -1
	}
	s.playerReportSelfNative4D9900(unit)
	if !reflect.DeepEqual(packets, [][]byte{{74, 37, 0, 0, 0}, {91, 4}}) || enchantmentPlayer.EquipmentEnchantCache != 4 || goldPlayer.EquipmentEnchantCache != 0 {
		t.Fatalf("gold/item-enchantment order=%x item-enchantment cache=%d entry cache=%d", packets, enchantmentPlayer.EquipmentEnchantCache, goldPlayer.EquipmentEnchantCache)
	}
}
