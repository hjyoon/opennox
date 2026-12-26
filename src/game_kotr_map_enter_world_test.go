package opennox

import (
	"bytes"
	"encoding/binary"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestLoadedKOTRMapAssignsItsOwnCrowns(t *testing.T) {
	legacy.InitBlobData()
	oldServer, oldBusy := noxServer, legacy.CoopLoadPending_4DCC80()
	t.Cleanup(func() {
		noxServer = oldServer
		legacy.SetCoopLoadPending_4DCC70(oldBusy)
	})
	const frame = 0x11223344
	const crownType = 37
	const kotr, arena = noxflags.GameModeKOTR, noxflags.GameModeArena
	slots := [...]ntype.PlayerInd{4, 11, 24}
	unitTeams := [...]server.TeamID{2, 1, 2}
	type match struct {
		*Server
		units        [3]*server.Object
		updates      [3]*server.PlayerUpdateData
		crowns       [2]*server.Object
		crownUpdates [2]*server.CrownUpdateData
	}
	newMatch := func(t *testing.T) *match {
		t.Helper()
		s := NewServer(nil, console.NewMultiPrinter(), strman.New())
		t.Cleanup(s.Close)
		s.Map.Init()
		t.Cleanup(s.Map.Free)
		s.NetList.Init()
		t.Cleanup(s.NetList.Free)
		if !s.Objs.Init(6) {
			t.Fatal("could not initialize the object pool")
		}
		return &match{Server: s}
	}
	populate := func(t *testing.T, m *match) {
		t.Helper()
		for _, team := range []server.TeamID{1, 2} {
			m.Teams.GetOrCreate(team)
		}
		for i, slot := range slots {
			unit := m.Objs.NewObject(&server.ObjectType{})
			player := m.Players.ResetInd(slot)
			update := &server.PlayerUpdateData{Player: player, CrownPickupFrame: 0x42}
			unit.ObjClass, unit.UpdateData = object.ClassPlayer, unsafe.Pointer(update)
			unit.NetCode, unit.CarryCapacity = uint32(51+i), 80
			player.Active, player.PlayerInd, player.NetCodeVal, player.PlayerUnit = 1, byte(slot), unit.NetCode, unit
			m.Teams.AttachObject(unit.TeamPtr(), unitTeams[i])
			m.units[i], m.updates[i] = unit, update
		}
		m.Players.ResetInd(server.HostPlayerIndex).Active = 1 // The original draw can visit an active record with no unit.
		for i := range m.crowns {
			crown := m.Objs.NewObject(&server.ObjectType{})
			crown.NetCode, crown.TypeInd, crown.Weight = uint32(91+i), crownType, 1
			crown.TeamVal.ID = server.TeamID(i + 1)
			update := &server.CrownUpdateData{PickupTarget: m.units[0]}
			crown.UpdateData = unsafe.Pointer(update)
			m.CreateObjectAt(crown, nil, types.Ptf(210+float32(i)*20, 220))
			m.Teams.SetTeamFlag(m.Teams.ByID(crown.TeamVal.ID), crown)
			m.crowns[i], m.crownUpdates[i] = crown, update
		}
		m.ObjectsAddPending()
		m.SetFrame(frame)
		m.Rand.Logic.Reset(11)
	}

	for _, tc := range []struct {
		name            string
		active, loading noxflags.GameFlag
		useTeams        bool
		held, reject    bool
		first, second   int
		index           int
	}{
		{name: "both crowns", active: arena, loading: kotr, useTeams: true, first: 1, second: 2, index: 15},
		{name: "held crown", active: kotr, loading: kotr, useTeams: true, held: true, first: -1, second: 0, index: 12},
		{name: "rejected crown", active: arena, loading: kotr, useTeams: true, reject: true, first: -1, second: 2, index: 15},
		{name: "KOTR without teams", active: kotr, loading: kotr, first: -1, second: -1, index: 11},
		{name: "Arena with teams", active: kotr, loading: arena, useTeams: true, first: -1, second: -1, index: 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, loading := newMatch(t), newMatch(t)
			noxServer = active.Server
			active.GameFlags.Flags_5D53A4 = noxflags.GameHost | tc.active
			active.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
			loading.GameFlags.Flags_5D53A4 = noxflags.GameHost | tc.loading
			if tc.useTeams {
				loading.GameFlags.GameplayFlags_654D60 = noxflags.GameplayUseTeams
			}
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			populate(t, active)
			populate(t, loading)
			if tc.held {
				loading.crowns[0].InvHolder = loading.units[1]
				loading.units[1].InvFirstItem = loading.crowns[0]
			}
			if tc.reject {
				loading.units[1].CarryCapacity = 0
			}
			active.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int {
				t.Error("Crown assignment sent an inventory packet through the active match")
				return 0
			}
			type report struct {
				slot   int
				packet []byte
			}
			var pickups, wantPickups []report
			var wantNotices []byte
			for i, who := range [2]int{tc.first, tc.second} {
				if who == -1 {
					continue
				}
				packet := []byte{byte(netmsg.MSG_REPORT_PICKUP), byte(91 + i), 0, crownType, 0}
				wantPickups = append(wantPickups, report{int(slots[who]), packet})
				wantNotices = append(wantNotices, byte(netmsg.MSG_INFORM), server.InformCrownPickedUp)
				wantNotices = binary.LittleEndian.AppendUint32(wantNotices, uint32(51+who))
				wantNotices = binary.LittleEndian.AppendUint32(wantNotices, uint32(i+1))
			}
			loading.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
				if len(packet) != 5 || related != nil || remove != 0 || sequence != server.ImportantPacketSequenced {
					t.Errorf("unexpected Crown pickup packet %x to %d", packet, recipient)
				}
				pickups = append(pickups, report{recipient, bytes.Clone(packet)})
				return 1
			}
			loading.finishLoadedServerMap_4D1F94()
			if got := loading.Rand.Logic.Index(); got != tc.index || active.Rand.Logic.Index() != 11 {
				t.Errorf("Crown selection RNG = %d/%d, want %d/11", got, active.Rand.Logic.Index(), tc.index)
			}
			if len(pickups) != len(wantPickups) {
				t.Errorf("Crown pickup packets = %v, want %v", pickups, wantPickups)
			} else {
				for i, got := range pickups {
					if got.slot != wantPickups[i].slot || !bytes.Equal(got.packet, wantPickups[i].packet) {
						t.Errorf("Crown pickup %d = %x to %d, want %x to %d", i, got.packet, got.slot, wantPickups[i].packet, wantPickups[i].slot)
					}
				}
			}
			for _, slot := range slots {
				if got := loading.NetList.CopyPacketsA(slot, netlist.Kind1); !bytes.Equal(got, wantNotices) {
					t.Errorf("slot %d received %x, want %x", slot, got, wantNotices)
				}
				if got := active.NetList.CopyPacketsA(slot, netlist.Kind1); len(got) != 0 {
					t.Errorf("active match's slot %d received %x", slot, got)
				}
			}
			for i, who := range [2]int{tc.first, tc.second} {
				crown := loading.crowns[i]
				if who >= 0 {
					unit := loading.units[who]
					if crown.InvHolder != unit || crown.Owner() != unit || unit.InvFirstItem != crown ||
						crown.Flags().Has(object.FlagActive) || loading.crownUpdates[i].PickupTarget != nil ||
						loading.updates[who].CrownPickupFrame != frame ||
						!unit.HasEnchant(server.ENCHANT_CROWN) || unit.BuffsPower[server.ENCHANT_CROWN] != 5 {
						t.Errorf("Crown %d was not transferred from the map to slot %d with its enchant", i+1, slots[who])
					}
				} else if i == 0 && tc.reject {
					if crown.InvHolder != nil || !crown.Flags().Has(object.FlagActive) || loading.crownUpdates[i].PickupTarget != nil {
						t.Error("a rejected Crown pickup should leave the item in the map and clear the pending target")
					}
				} else if i == 0 && tc.held {
					if crown.InvHolder != loading.units[1] || loading.updates[1].CrownPickupFrame != 0x42 {
						t.Error("a held Crown should not be assigned again")
					}
				} else if crown.InvHolder != nil || !crown.Flags().Has(object.FlagActive) {
					t.Errorf("Crown %d moved without a team assignment", i+1)
				}
				if active.crowns[i].InvHolder != nil || !active.crowns[i].Flags().Has(object.FlagActive) {
					t.Errorf("loading a map moved the active match's Crown %d", i+1)
				}
			}
			runtime.KeepAlive(active)
			runtime.KeepAlive(loading)
		})
	}
}
