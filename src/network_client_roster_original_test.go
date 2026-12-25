package opennox

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netalias"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type originalRosterPlayer struct {
	Code, PrivateID, Rank, Deaths, Armor, Weapon, Status, Treasure, Goal uint32
	Score                                                                int32
	Active                                                               bool
	Login                                                                string
	Info                                                                 []byte
	Name                                                                 []uint16
}

type originalRosterMessage struct {
	Color         console.Color
	Console       string
	Index, Expiry uint32
	Units         []uint16
	Active        bool
	Member        server.TeamID
	Count         uint32
}

type originalRosterCase struct {
	Name, Route, Catalog, Slot, Configured, Live, Drawable string
	Host, Quest, Local, Member, Ladder, Follow             bool
	StartPending, StartAcquired                            bool
	Connected                                              *bool
	PlayState                                              *int
	Seed, NextRNG, Consumed, FollowConsumed                int
	Packet                                                 []byte
	Player                                                 *originalRosterPlayer
	LocalCode                                              uint32
	Selected                                               string
	Acquired, CountAfter                                   uint32
	ResetWords                                             [4]uint32
	MemberAfter                                            server.TeamID
	Messages                                               []originalRosterMessage
	LadderRequests                                         []string
}

type rosterTestPrinter func(console.Color, string)

func (p rosterTestPrinter) Print(color console.Color, text string) { p(color, text) }
func (p rosterTestPrinter) Printf(color console.Color, format string, args ...any) {
	p(color, fmt.Sprintf(format, args...))
}

func TestPlayerRosterNoticeBounded40202F(t *testing.T) {
	buffer := [6]uint16{0x1234, 1, 2, 3, 4, 0x5678}
	legacy.FormatWideStringNotice_40202F(buffer[1:5], "%99999999999999999999s", []uint16{'X'})
	if want := [6]uint16{0x1234, ' ', ' ', ' ', 0, 0x5678}; buffer != want {
		t.Fatalf("oversized width wrote %04x, want %04x", buffer, want)
	}
	legacy.FormatWideStringNotice_40202F(buffer[1:5], "%ls")
	if want := [6]uint16{0x1234, '%', 'l', 's', 0, 0x5678}; buffer != want {
		t.Fatalf("missing argument wrote %04x, want %04x", buffer, want)
	}
}

func snapshotRosterPlayer(t *testing.T, p *server.Player) *originalRosterPlayer {
	t.Helper()
	info := make([]byte, server.PlayerInfoWireSize)
	if err := p.Info().MarshalBinaryTo(info); err != nil {
		t.Fatal(err)
	}
	return &originalRosterPlayer{
		Code: p.NetCodeVal, PrivateID: p.PrivateTeamID, Active: p.IsActive(), Rank: p.WOLLadderRankWord,
		Info: info, Name: slices.Clone(p.NameFinal[:alloc.StrLenS(p.NameFinal[:])]), Login: p.WOLLoginName(),
		Score: p.Score, Deaths: p.DeathCount, Armor: p.ArmorEquip, Weapon: p.WeaponEquip, Status: p.StatusFlags,
		Treasure: p.TreasureCount, Goal: p.TreasureGoal,
	}
}

func TestClientRosterNoticesAgainstGAMEEXE(t *testing.T) {
	const isolated = "OPENNOX_TEST_CLIENT_ROSTER_NOTICES"
	if os.Getenv(isolated) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestClientRosterNoticesAgainstGAMEEXE$", "-test.count=1", "-test.timeout=45s")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated player roster test: %v\n%s", err, out)
		}
		return
	}

	legacy.InitBlobData()
	path := "legacy/testdata/client_roster_notices_original.json"
	if external := os.Getenv("OPENNOX_ROSTER_ORIGINAL_FIXTURE"); external != "" {
		path = external
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256 string
		Catalogs         map[string][]byte
		Cases            []originalRosterCase
	}
	if err := json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.Cases) < 128 {
		t.Fatal("incomplete player roster evidence for GAME.EXE")
	}
	catalogs := map[string]*strman.StringManager{"unloaded": strman.New()}
	dir := t.TempDir()
	for name, payload := range original.Catalogs {
		path := filepath.Join(dir, name+".csf")
		if err := os.WriteFile(path, payload, 0600); err != nil {
			t.Fatal(err)
		}
		sm := strman.New()
		if err := sm.ReadCSF(path); err != nil {
			t.Fatal(err)
		}
		catalogs[name] = sm
	}

	world := &Server{Server: server.New(nil, console.NewMultiPrinter(), strman.New())}
	t.Cleanup(world.Server.Close)
	front := &Client{Client: &client.Client{Server: world.Server, Log: slog.New(slog.DiscardHandler)}, srv: world}
	noxClient, noxServer = front, world
	legacy.GetServer = func() legacy.Server { return world }
	legacy.GetClient = func() legacy.Client { return front }
	legacy.Set_nox_server_sanctuaryHelp_54276(0)
	world.SetFrame(37)
	world.SetTickRate(30)
	const localCode, remoteCode, teamID = 0x1234, 0x1235, 3
	team := world.Teams.Create(teamID)
	team.SetNameAndMode_418800("Harbor", 0)
	seedAlias := netalias.Entry{Code: 0xa7a7, TypeID: 0xa7a7, Deadline: 0xa7a7a7a7}
	otherRNG := world.Rand.Other.Index()

	for _, tc := range original.Cases {
		t.Run(tc.Catalog+"/"+tc.Name, func(t *testing.T) {
			sm := catalogs[tc.Catalog]
			if sm == nil {
				t.Fatalf("missing fixture catalog %q", tc.Catalog)
			}
			world.Strings().ReplaceWith(sm)
			world.Rand.Logic.Reset(tc.Seed)
			legacy.ResetCenterMessages_445450()
			legacy.ClientSetPlayerNetCode(localCode)
			legacy.SetClientNameChangeNoticePending_6F9854(bool2int(tc.StartPending))
			legacy.SetClientGameSettingsAcquired_4169D0(uint32(bool2int(tc.StartAcquired)))
			legacy.SetInternetGameFlag_85B7B0(bool2int(tc.Ladder))
			legacy.SetMapChangeFrame_6F9838(73)
			front.networkDiagnostics.serverFrameGapCount_853BA8 = 29
			front.networkDiagnostics.rejectedServerTimestamps_85B474 = 5
			front.networkDiagnostics.clientRoundTripTime_85298C = 11 * time.Millisecond
			for i := range front.objectAliases_6F8D58 {
				front.objectAliases_6F8D58[i] = seedAlias
			}
			legacy.SwapClientConnectionWord_69B828(uint32(bool2int(tc.Connected == nil || *tc.Connected)))
			nox_game_playState_811372 = 3
			if tc.PlayState != nil {
				nox_game_playState_811372 = *tc.PlayState
			}
			noxflags.ResetGame()
			if tc.Host {
				noxflags.SetGame(noxflags.GameHost)
			}
			if tc.Quest {
				noxflags.SetGame(noxflags.GameModeQuest)
			}
			if tc.Follow {
				noxflags.SetGame(noxflags.GameModeChat)
			}
			const liveSettingsOffset = 0x62F048 - 0x5D4594
			clear(memmap.Slice(0x5D4594, liveSettingsOffset)[:2*server.SettingsRecordSizePE32])
			for i := range 32 {
				p := world.Players.ResetInd(ntype.PlayerInd(i))
				if tc.Slot == "full" {
					p.NetCodeVal = uint32(i + 1)
				} else {
					p.ClearActiveSlot_4DE85E()
				}
			}
			target := world.Players.ResetInd(0)
			if tc.Slot == "fresh" || tc.Slot == "missing" {
				target.ClearActiveSlot_4DE85E()
			}
			local := world.Players.ResetInd(31)
			local.NetCodeVal = localCode
			local.SetName("Local")
			setCurPlayer(local)

			code := uint32(remoteCode)
			if tc.Local {
				code = localCode
				setCurPlayer(target)
			}
			if tc.Slot == "" || tc.Slot == "existing" {
				target.NetCodeVal, target.PrivateTeamID = code, 0x11223344
				target.WOLLadderRankWord, target.StatusFlags = 0x1122, 0x400
				target.ArmorEquip, target.WeaponEquip = 11, 22
				target.Score, target.DeathCount = 52, 17
				target.TreasureCount, target.TreasureGoal = 5, 8
				target.SetWOLLoginName("Prior")
				name := "Rin 바다"
				if tc.Live != "" {
					name = tc.Live
				}
				target.SetName(name)
			} else if tc.Slot == "full" {
				target.NetCodeVal = 1
			}
			configured := "Local"
			if tc.Configured != "" {
				configured = tc.Configured
			}
			alloc.StrCopyZero16(clientPlayerInfo().NameBuf[:], configured)

			drawable := &client.Drawable{NetCode32: code}
			if tc.Drawable == "player" {
				drawable.ObjClass = object.ClassPlayer
			}
			front.Objs.DrawableHead_6D3DC0 = nil
			if tc.Drawable != "" || tc.Member {
				front.Objs.DrawableHead_6D3DC0 = drawable
			}
			if tc.Member {
				world.Teams.AttachObject(&drawable.TeamVal, teamID)
			}
			t.Cleanup(func() { world.Teams.DetachObject(&drawable.TeamVal) })

			var ladderRequests []string
			legacy.ActiveWestwoodLadderServer = func() (string, uint32) {
				if target.WOLLadderRankWord != 0 {
					t.Errorf("ladder lookup preceded rank reset")
				}
				ladderRequests = append(ladderRequests, target.WOLLoginName())
				return "", 0
			}
			messages := make([]originalRosterMessage, 0)
			out := rosterTestPrinter(func(color console.Color, text string) {
				index := uint32((len(messages) + 1) % 3)
				offset := uintptr(0x69D790-0x5D4594) + uintptr(index)*0x284
				slot := memmap.PtrT[[318]uint16](0x5D4594, offset)
				units := slices.Clone(slot[:alloc.StrLenS(slot[:])])
				// Read the published PE32 count, which TeamCreateAt writes
				// after the HUD call. The Go links are already observable.
				count := reflect.ValueOf(team).Elem().FieldByName("memberCount").Uint()
				messages = append(messages, originalRosterMessage{
					Color: color, Console: text, Index: index, Units: units,
					Expiry: memmap.Uint32(0x5D4594, offset+0x27c),
					Active: target.IsActive(), Member: drawable.TeamVal.ID, Count: uint32(count),
				})
			})
			cn := console.New(out)
			legacy.GetConsole = func() *console.Console { return cn }

			runPacket := func(packet []byte, want int) {
				t.Helper()
				withNextOp := append(slices.Clone(packet), byte(netmsg.MSG_DRAW_FRAME))
				originalBytes := slices.Clone(withNextOp)
				var times clientDatagramTimestamps48EA70
				if got := front.decodeClientPacket_48EA70(0, netmsg.Op(packet[0]), withNextOp, &times); got != want {
					t.Errorf("packet 0x%02x consumed %d bytes, want %d", packet[0], got, want)
				}
				if !bytes.Equal(withNextOp, originalBytes) {
					t.Errorf("packet 0x%02x was modified", packet[0])
				}
			}
			runPacket(tc.Packet, tc.Consumed)
			if tc.Follow {
				reply := [server.ServerGUISettingsPacketSize]byte{byte(netmsg.MSG_UPDATE_GUI_GAME_SETTINGS)}
				runPacket(reply[:], tc.FollowConsumed)
			}

			if tc.Player != nil {
				if got := snapshotRosterPlayer(t, target); !reflect.DeepEqual(got, tc.Player) {
					t.Errorf("player = %+v, want %+v", got, tc.Player)
				}
			}
			wantSelected := local
			if tc.Selected == "case" {
				wantSelected = target
			}
			if getCurPlayer() != wantSelected || uint32(legacy.ClientPlayerNetCode()) != tc.LocalCode {
				t.Errorf("current player %p and netcode %d, want %p and %d", getCurPlayer(), legacy.ClientPlayerNetCode(), wantSelected, tc.LocalCode)
			}
			if !reflect.DeepEqual(messages, tc.Messages) {
				t.Errorf("HUD and console = %+v, want %+v", messages, tc.Messages)
			}
			if drawable.TeamVal.ID != tc.MemberAfter || world.Teams.MemberCount(team) != int(tc.CountAfter) {
				t.Errorf("team = %d with %d members, want %d with %d", drawable.TeamVal.ID, world.Teams.MemberCount(team), tc.MemberAfter, tc.CountAfter)
			}
			if acquired := legacy.ClientGameSettingsAcquired_4169C0(); acquired != tc.Acquired || !slices.Equal(ladderRequests, tc.LadderRequests) {
				t.Errorf("settings word %d and ladder requests %v, want %d and %v", acquired, ladderRequests, tc.Acquired, tc.LadderRequests)
			}
			if world.Rand.Logic.Index() != tc.NextRNG || world.Rand.Other.Index() != otherRNG {
				t.Errorf("logic RNG at %d, want %d with unchanged other RNG", world.Rand.Logic.Index(), tc.NextRNG)
			}
			reset := [4]uint32{
				uint32(legacy.MapChangeFrame_6F9838()),
				uint32(front.networkDiagnostics.serverFrameGapCount_853BA8),
				uint32(front.networkDiagnostics.rejectedServerTimestamps_85B474),
				uint32(front.networkDiagnostics.clientRoundTripTime_85298C / time.Millisecond),
			}
			if reset != tc.ResetWords {
				t.Errorf("map/gap/rejected/RTT = %v, want %v", reset, tc.ResetWords)
			}
			wantAlias := seedAlias
			if tc.Route == "identity" && !tc.Host {
				wantAlias = netalias.Entry{}
			}
			for i, alias := range front.objectAliases_6F8D58 {
				if alias != wantAlias {
					t.Fatalf("join identity left alias %d as %+v, want %+v", i, alias, wantAlias)
				}
			}
		})
	}
}
