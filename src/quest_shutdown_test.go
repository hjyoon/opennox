package opennox

import (
	"encoding/binary"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestQuestStatRefreshUsesLivePlayerSlots(t *testing.T) {
	for _, mode := range []struct {
		name    string
		restore bool
	}{
		{name: "reset and broadcast"},
		{name: "restore and broadcast", restore: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			core := server.NewHigh(nil, nil, strman.New())
			previous, flags := noxServer, noxflags.GetGame()
			t.Cleanup(func() {
				noxServer = previous
				noxflags.ResetGame()
				noxflags.SetGame(flags)
				core.Close()
			})
			s := &Server{Server: core}
			noxServer = s
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameModeQuest | noxflags.GameOnline)
			const first, departing, arriving = 2, 5, 8
			for _, slot := range []ntype.PlayerInd{first, departing, arriving} {
				record := core.Players.ByIndRaw(slot)
				unit, freeUnit := alloc.NewHigh(server.Object{})
				update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
				health, freeHealth := alloc.NewHigh(server.HealthData{})
				t.Cleanup(freeUnit)
				t.Cleanup(freeUpdate)
				t.Cleanup(freeHealth)
				unit.ObjClass, unit.UpdateData, unit.HealthData = object.ClassPlayer, unsafe.Pointer(update), health
				update.Player = record
				record.PlayerInd, record.PlayerUnit = uint8(slot), unit
				record.Info().SetPlayerClass(player.Wizard)
				if slot != arriving {
					record.Active = 1
				}
			}
			wantMultipliers := [4]float32{3, 3, 1, 1}
			if mode.restore {
				*core.Players.ClassStatsMult(player.Wizard) = server.ClassStats{Health: 2, Mana: 4, Strength: 6, Speed: 8}
				core.Players.SaveStatMultipliers()
				core.Players.ResetStatMultipliers()
				wantMultipliers = [4]float32{2, 4, 6, 8}
			}

			var packets []int
			core.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
				if len(packet) != 17 || packet[0] != byte(netmsg.MSG_STAT_MULTIPLIERS) ||
					related != nil || remove != 1 || sequence != server.ImportantPacketUnsequenced {
					t.Fatalf("packet to %d: %x, related=%p remove=%d sequence=%d", recipient, packet, related, remove, sequence)
				}
				for i, value := range wantMultipliers {
					if got := binary.LittleEndian.Uint32(packet[1+4*i:]); got != math.Float32bits(value) {
						t.Fatalf("multiplier %d bits = %#08x, want %g", i, got, value)
					}
				}
				if record := core.Players.ByIndRaw(ntype.PlayerInd(recipient)); record.StatsReportPending != 1 {
					t.Fatalf("slot %d sent multipliers before refreshing stats", recipient)
				}
				packets = append(packets, recipient)
				if recipient == first {
					core.Players.ByIndRaw(departing).Active = 0
					core.Players.ByIndRaw(arriving).Active = 1
				}
				return 1
			}

			if mode.restore {
				s.restoreSavedPlayerStats_4D6B10(true)
			} else {
				s.resetPlayerStatMultipliers_4D6A60()
			}
			if want := []int{first, arriving}; !slices.Equal(packets, want) {
				t.Fatalf("packet recipients = %v, want %v", packets, want)
			}
			if record := core.Players.ByIndRaw(departing); record.StatsReportPending != 0 {
				t.Fatal("stats were refreshed for the slot that left")
			}
		})
	}
}
