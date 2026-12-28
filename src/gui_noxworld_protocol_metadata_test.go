package opennox

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"github.com/opennox/lobby"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestNoxWorldSelectionUsesObservedProtocolWithoutGuessing(t *testing.T) {
	oldHost := clientGetServerHost()
	t.Cleanup(func() { noxWorldClearSelectedServer(); clientSetServerHost(oldHost) })
	for _, version := range []uint32{0x0001039a, 0x000f039a, 0, 0x8001039a, 0xffffffff} {
		for _, res := range []string{`{}`, `{"high_res":true,"width":1920,"height":1080}`, `{"width":640,"height":480}`} {
			t.Run(fmt.Sprintf("%08x/%s", version, res), func(t *testing.T) {
				var srv discover.Server
				data := fmt.Sprintf(`{"name":"ProtocolHost","addr":"127.0.0.1","port":18590,"map":"estate","res":%s,"protocol_version":%d}`, res, version)
				if err := json.Unmarshal([]byte(data), &srv); err != nil {
					t.Fatal(err)
				}
				srv.WestwoodProtocolVersion = new(uint32(0x11223344))
				if err := noxWorldSetSelectedServer(srv); err != nil {
					t.Fatal(err)
				}
				if got := noxWorldSelected.Version(); got != version {
					t.Fatalf("selected protocol = %#08x, want observed %#08x (res=%s)", got, version, res)
				}
				if noxWorldSelected.ServerName() != "ProtocolHost" || noxWorldSelected.Port() != 18590 || clientGetServerHost() != "127.0.0.1" {
					t.Fatal("selected endpoint/name changed")
				}
			})
		}
	}
}

func TestNoxWorldSelectionKeepsResolutionFallbackWhenProtocolUnknown(t *testing.T) {
	oldHost := clientGetServerHost()
	t.Cleanup(func() { noxWorldClearSelectedServer(); clientSetServerHost(oldHost) })
	for _, metadata := range []string{"", `,"protocol_version":null`} {
		for _, tc := range []struct {
			res  string
			want uint32
		}{
			{`{}`, 0x0001039a},
			{`{"high_res":true}`, 0x000f039a},
			{`{"width":1025}`, 0x000f039a},
			{`{"height":769}`, 0x000f039a},
			{`{"width":1024,"height":768}`, 0x0001039a},
		} {
			t.Run(metadata+tc.res, func(t *testing.T) {
				var srv discover.Server
				data := `{"name":"FallbackHost","addr":"127.0.0.1","port":18590,"res":` + tc.res + metadata + `}`
				if err := json.Unmarshal([]byte(data), &srv); err != nil {
					t.Fatal(err)
				}
				if err := noxWorldSetSelectedServer(srv); err != nil {
					t.Fatal(err)
				}
				if got := noxWorldSelected.Version(); got != tc.want {
					t.Fatalf("fallback protocol = %#08x, want %#08x", got, tc.want)
				}
			})
		}
	}
}

func TestNoxWorldSelectionUsesObservedWestwoodVersion(t *testing.T) {
	for _, version := range []uint32{0, 0x110f039a, 0xffffffff} {
		srv := discover.Server{
			Game: lobby.Game{Res: lobby.Resolution{
				HighRes: true, Width: 1920, Height: 1080,
			}},
			WestwoodProtocolVersion: &version,
		}
		if got := noxWorldServerRecord(srv).ProtocolVersion; got != version {
			t.Fatalf("server record version = %#x, want observed Westwood version %#x", got, version)
		}
	}
}

func TestNoxWorldSelectedRecordRetainsAdvertisedRules(t *testing.T) {
	oldHost := clientGetServerHost()
	t.Cleanup(func() { noxWorldClearSelectedServer(); clientSetServerHost(oldHost) })
	rules := discover.ServerFilterInfo{
		Status:                 0x24,
		ExperienceLimits:       0xa6,
		Resolution:             0x81,
		RestrictedPingMin:      0xffff,
		RestrictedPingMax:      0x8234,
		MapX:                   -32768,
		MapY:                   32767,
		Flags:                  uint16(noxflags.GameModeCTF | noxflags.GameOnline),
		MapName:                "NineChars",
		Spells:                 [20]byte{0x21, 0x41},
		Weapons:                [4]byte{0x20, 0x40, 0x80, 'N'},
		Armor:                  [4]byte{0x03, 0x04, 0x05, 0x06},
		ScoreLimitOrQuestStage: 0x8123,
		TimeLimitMinutes:       19,
		NewGame:                3,
	}
	srv := discover.Server{
		Game:       lobby.Game{Address: "127.0.0.1", Port: 18590, Map: "estate", Mode: lobby.ModeArena},
		FilterInfo: &rules,
	}
	if err := noxWorldSetSelectedServer(srv); err != nil {
		t.Fatal(err)
	}
	if noxWorldSelected.AccessFlags != rules.Status || noxWorldSelected.ResolutionAndFlags != rules.Resolution ||
		noxWorldSelected.Flags() != noxflags.GameFlag(rules.Flags) || noxWorldSelected.MapName() != rules.MapName {
		t.Fatalf("selected room retained incorrect access, display, mode, or map fields: %+v", noxWorldSelected)
	}
	if noxWorldSelected.AllowedSpellMask != rules.Spells ||
		noxWorldSelected.AllowedWeaponMask != rules.Weapons || noxWorldSelected.AllowedArmorMask != rules.Armor {
		t.Fatal("selected room dropped advertised spells, weapons, or armor")
	}
	if noxWorldSelected.ExperienceLimits != rules.ExperienceLimits ||
		noxWorldSelected.RestrictedPingMin != [2]byte{0xff, 0xff} ||
		noxWorldSelected.RestrictedPingMax != [2]byte{0x34, 0x82} ||
		noxWorldSelected.MapX != rules.MapX || noxWorldSelected.MapY != rules.MapY ||
		noxWorldSelected.QuestLevel() != int(rules.ScoreLimitOrQuestStage) ||
		noxWorldSelected.TimeLimitMinutes != rules.TimeLimitMinutes || noxWorldSelected.NewGame != rules.NewGame {
		t.Fatalf("selected room dropped advertised settings: %+v", noxWorldSelected)
	}
}

func TestNoxWorldLegacyRegionUsesAdvertisedCoordinates(t *testing.T) {
	oldRegion := legacy.LobbySelectedRegion_59C574()
	oldJoin := legacy.LobbyJoinPending_69B558()
	oldDiscovery := lobbyDiscoveryComplete_69B568
	oldMode, oldFilter := legacy.ServerBrowserFilter_48A020(0)
	// Load the original rectangle table without starting the renderer.
	bounds := memmap.PtrT[[4][4]int16](0x587000, 0x59c5e8-0x587000)
	oldBounds := *bounds
	*bounds = [4][4]int16{{0, 0, 384, 424}, {384, 0, 768, 424}, {0, 424, 384, 848}, {384, 424, 768, 848}}
	legacy.SetLobbySelectedRegion_59C574(1)
	legacy.SetLobbyJoinPending_69B558(0)
	lobbyDiscoveryComplete_69B568 = 0
	legacy.StoreServerBrowserFilter_489FF0(0, 0, legacy.WOLServerFilter{})
	t.Cleanup(func() {
		*bounds = oldBounds
		legacy.ClearLobbyServerList_49FFA0(0)
		legacy.SetLobbyServerResultCount_69B584(0)
		legacy.SetLobbySelectedRegion_59C574(oldRegion)
		legacy.SetLobbyJoinPending_69B558(oldJoin)
		lobbyDiscoveryComplete_69B568 = oldDiscovery
		legacy.StoreServerBrowserFilter_489FF0(0, oldMode, oldFilter)
	})

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	room := discover.Server{
		Game:       lobby.Game{Address: "127.0.0.1", Port: 18590, Name: "Region check"},
		FilterInfo: &discover.ServerFilterInfo{MapX: 500, MapY: 100},
	}
	handleLobbyDiscoveryResult_4375F0(log, room)
	mapped := room
	mapped.Address, mapped.Port = "[::ffff:127.0.0.1]:18590", 0
	handleLobbyDiscoveryResult_4375F0(log, mapped)
	room.Port++
	room.FilterInfo.MapX = 100
	handleLobbyDiscoveryResult_4375F0(log, room)
	first := !legacy.IsNewLobbyServerEndpoint_4A0410(room.Address, 18590)
	second := !legacy.IsNewLobbyServerEndpoint_4A0410(room.Address, 18591)
	if count := legacy.LobbyServerResultCount_69B584(); !first || second || count != 1 {
		t.Fatalf("selected-region rooms: inside %v, outside %v, total %d", first, second, count)
	}
}
