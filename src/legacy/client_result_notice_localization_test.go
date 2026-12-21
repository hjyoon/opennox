package legacy

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type resultNoticeConsoleLine struct {
	Color console.Color
	Text  string
}

type resultNoticeTestPrinter struct{ lines []resultNoticeConsoleLine }

func (p *resultNoticeTestPrinter) Print(color console.Color, line string) {
	p.lines = append(p.lines, resultNoticeConsoleLine{Color: color, Text: line})
}

func (p *resultNoticeTestPrinter) Printf(color console.Color, format string, args ...any) {
	p.Print(color, fmt.Sprintf(format, args...))
}

type originalResultNotice struct {
	Route, Catalog, Key, Text, HUDText       string
	NonOverlappingText                       string
	Seed, NextRNG, Size                      int
	Frame, Previous, HUDIndex, Expires       uint32
	Flags, AfterFlags                        noxflags.GameFlag
	Connected, Female, NoLocalPlayer         bool
	ChangeLocal, ChangeMembership            bool
	Style                                    int32
	Clock                                    uint64
	Winner, Identity                         uint16
	Member                                   server.TeamID
	Cause, Item                              byte
	Cached, Goal, Stamp, NewScore, NewDeaths *uint32
	NewTreasure, NewGoal                     *uint16
	Audio                                    [][2]int
	Steps                                    []string
	Console                                  []resultNoticeConsoleLine
	Counters                                 []uint32
	TitleCalls                               []int
}

func TestClientResultNoticeLocalizationAgainstGAMEEXE(t *testing.T) {
	const child = "OPENNOX_TEST_RESULT_NOTICE_LOCALIZATION"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestClientResultNoticeLocalizationAgainstGAMEEXE$", "-test.count=1")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated result notice comparison: %v\n%s", err, out)
		}
		return
	}
	InitBlobData()
	catalogs, cases := loadOriginalScreenCatalogs[originalResultNotice](t, "client_result_notice_localization_original.json", 75)
	world := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	getWorld := func() Server { return clientInformTestServer{core: world} }
	GetServer = getWorld
	front := &matchWinnerTestClient{}
	GetClient = func() Client { return front }
	noxflags.SetEngine(noxflags.EngineNoRendering)
	const local, remote = 0x1234, 0x1235
	players := world.Players.ListSlots()
	const localSlot, remoteSlot = 3, 7
	localPlayer, otherPlayer := players[localSlot], players[remoteSlot]
	team, anotherTeam := world.Teams.Create(1), world.Teams.Create(2)
	team.SetNameAndMode_418800("Sable", 0)
	anotherTeam.SetNameAndMode_418800("North", 0)
	drawable := &client.Drawable{NetCode32: local}
	front.core.Objs.DrawableHead_6D3DC0 = drawable
	textBuffer := memmap.PtrT[[roundEndOverlayTextUnits]uint16](centerMessageBase, roundEndOverlayTextOffset_69A704)
	style := memmap.PtrInt32(centerMessageBase, roundEndOverlayStyleOffset_69A5C8)
	started := memmap.PtrUint64(centerMessageBase, RoundEndDisplayStartTicksOffset_69A918)
	settings := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(0))
	settings.ScoreLimit = 5
	gameFPSHook = func() uint32 { return 30 }
	fieldGuides[1] = fieldGuideEntry{thingType: 1, name: alloc.InternCString16("Creature")}
	ops := map[string]netmsg.Op{
		"playerResult": netmsg.MSG_REPORT_DEATHMATCH_WINNER,
		"teamResult":   netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER,
		"flagResult":   netmsg.MSG_REPORT_FLAG_WINNER,
		"ballResult":   netmsg.MSG_REPORT_FLAG_BALL_WINNER,
		"rules":        netmsg.MSG_REPORT_LESSON,
		"treasure":     netmsg.MSG_REPORT_TREASURE_COUNT,
		"spell":        netmsg.MSG_GAUNTLET,
		"guide":        netmsg.MSG_GAUNTLET,
		"ability":      netmsg.MSG_GAUNTLET,
		"key":          netmsg.MSG_GAUNTLET,
	}
	otherRandom := world.Rand.Other.Index()
	for i, tc := range cases {
		t.Run(fmt.Sprintf("%s/%s/%d", tc.Route, tc.Catalog, i), func(t *testing.T) {
			GetServer = getWorld
			noxflags.ResetGame()
			noxflags.SetGame(tc.Flags)
			world.Strings().ReplaceWith(catalogs[tc.Catalog])
			world.Rand.Logic.Reset(tc.Seed)
			ClientSetPlayerNetCode(local)
			world.Teams.DetachObject(&drawable.TeamVal)
			if tc.Member != 0 {
				world.Teams.AttachObject(&drawable.TeamVal, tc.Member)
			}
			team.Score, anotherTeam.Score = 3, 4
			for i, p := range []*server.Player{localPlayer, otherPlayer} {
				playerSlot := [...]byte{localSlot, remoteSlot}[i]
				*p = server.Player{Active: 1, PlayerInd: playerSlot, NetCodeVal: uint32(local + i), Score: 4, DeathCount: 6, LastScoreReportFrame: 8,
					TreasureCount: valueOr(tc.Cached, 3), TreasureGoal: valueOr(tc.Goal, 4), LastTreasureReportFrame: valueOr(tc.Stamp, 30)}
			}
			localPlayer.SetName("Rin")
			otherPlayer.SetName("다른")
			if tc.Female {
				localPlayer.Info().SetIsFemale(1)
			}
			identity := localPlayer
			if tc.Identity == remote {
				identity = otherPlayer
			}
			if tc.NoLocalPlayer {
				identity = nil
			}
			SetLocalClientPlayer_853BB0(identity)
			if tc.ChangeMembership || tc.ChangeLocal {
				GetServer = func() Server {
					index := world.Rand.Logic.Index()
					if tc.ChangeLocal && index == tc.Seed+1 {
						ClientSetPlayerNetCode(remote)
					}
					if tc.ChangeMembership && index == tc.Seed+2 {
						world.Teams.DetachObject(&drawable.TeamVal)
						world.Teams.AttachObject(&drawable.TeamVal, 2)
					}
					return getWorld()
				}
			}
			var titleCalls []int
			Nox_xxx_spellTitle_424930 = func(id int) (string, bool) {
				titleCalls = append(titleCalls, id)
				return "Spark", true
			}
			AbilityDisplayName_425260 = func(id int) string {
				titleCalls = append(titleCalls, id)
				return "Talent"
			}
			printer := new(resultNoticeTestPrinter)
			cn := console.New(printer)
			GetConsole = func() *console.Console { return cn }
			SetMapChangeFrame_6F9838(tc.Previous)
			gameFrameHook = func() uint32 { return tc.Frame }
			Nox_client_isConnected = func() bool { return tc.Connected }
			clientItemStorageNative.newestCenterMessageSlot_69DF1C = 2
			for j := uint32(0); j < centerMessageSlotCount; j++ {
				*centerMessageSlotAt_69D790(centerMessageMemory, j) = centerMessageSlot{}
			}
			alloc.StrCopyZero16(textBuffer[:], "Previous")
			*style, *started = 99, 12
			var audio [][2]int
			var timing []string
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				audio = append(audio, [2]int{int(id), volume})
				timing = append(timing, "sound")
			}
			PlatformTicks = func() uint64 {
				timing = append(timing, "timer")
				return 1<<32 + 1901
			}
			op, ok := ops[tc.Route]
			if !ok {
				t.Fatalf("unknown report path %q", tc.Route)
			}
			packet := tc.packet(op)
			originalPacket := bytes.Clone(packet)
			if consumed := Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, op, packet); consumed != tc.Size || !bytes.Equal(packet, originalPacket) {
				t.Errorf("consumed %d / %d with bytes %x", consumed, tc.Size, packet)
			}
			wantTiming := slices.DeleteFunc(slices.Clone(tc.Steps), func(step string) bool { return step != "sound" && step != "timer" })
			if !slices.Equal(audio, tc.Audio) || !slices.Equal(timing, wantTiming) || *started != tc.Clock || noxflags.GetGame() != tc.AfterFlags {
				t.Errorf("round effects = %v %v %#x %v, want %v %v %#x %v", audio, timing, *started, noxflags.GetGame(), tc.Audio, wantTiming, tc.Clock, tc.AfterFlags)
			}
			wantText := tc.Text
			// Keep the captured original output for FlagBall templates whose source and destination overlap.
			if tc.NonOverlappingText != "" {
				wantText = tc.NonOverlappingText
			}
			if text := alloc.GoString16S(textBuffer[:]); text != wantText || *style != tc.Style {
				t.Errorf("overlay = %q / %d, want %q / %d", text, *style, wantText, tc.Style)
			}
			index := clientItemStorageNative.newestCenterMessageSlot_69DF1C
			slot := centerMessageSlotAt_69D790(centerMessageMemory, index)
			if text := alloc.GoString16S(slot.text[:]); index != tc.HUDIndex || text != tc.HUDText || slot.expirationFrame != tc.Expires {
				t.Errorf("center = %d %q %d, want %d %q %d", index, text, slot.expirationFrame, tc.HUDIndex, tc.HUDText, tc.Expires)
			}
			if !slices.Equal(printer.lines, tc.Console) {
				t.Errorf("console = %v, want %v", printer.lines, tc.Console)
			}
			if tc.Route != "guide" && !slices.Equal(titleCalls, tc.TitleCalls) {
				t.Errorf("title lookups = %v, want %v", titleCalls, tc.TitleCalls)
			}
			if len(tc.Counters) != 0 {
				p := localPlayer
				if tc.Winner&0x7fff == remote {
					p = otherPlayer
				}
				counters := []uint32{uint32(p.Score), p.DeathCount, p.LastScoreReportFrame, p.TreasureCount, p.TreasureGoal, p.LastTreasureReportFrame}
				if !slices.Equal(counters, tc.Counters) {
					t.Errorf("score report state = %v, want %v", counters, tc.Counters)
				}
			}
			if world.Rand.Logic.Index() != tc.NextRNG || world.Rand.Other.Index() != otherRandom {
				t.Errorf("logic RNG = %d, want %d with the other stream unchanged", world.Rand.Logic.Index(), tc.NextRNG)
			}
		})
	}
}

func (tc originalResultNotice) packet(op netmsg.Op) []byte {
	data := make([]byte, tc.Size)
	data[0] = byte(op)
	switch tc.Route {
	case "rules":
		binary.LittleEndian.PutUint16(data[1:], tc.Winner)
		binary.LittleEndian.PutUint32(data[3:], valueOr(tc.NewScore, 19))
		binary.LittleEndian.PutUint32(data[7:], valueOr(tc.NewDeaths, 5))
	case "treasure":
		binary.LittleEndian.PutUint16(data[1:], tc.Winner)
		binary.LittleEndian.PutUint16(data[3:], valueOr(tc.NewTreasure, 5))
		binary.LittleEndian.PutUint16(data[5:], valueOr(tc.NewGoal, 6))
	case "playerResult", "teamResult", "flagResult", "ballResult":
		binary.LittleEndian.PutUint16(data[1:], tc.Winner)
		data[3] = tc.Cause
		binary.LittleEndian.PutUint32(data[4:], tc.Frame)
	case "spell", "guide", "ability":
		data[1] = map[string]byte{"spell": 30, "guide": 31, "ability": 32}[tc.Route]
		data[2] = 1
		binary.LittleEndian.PutUint16(data[3:], tc.Winner)
	case "key":
		key := tc.Key
		if key == "" {
			key = "TestQuestKey"
		}
		data[1], data[51] = 33, tc.Item
		copy(data[2:51], key)
	}
	return data
}

func valueOr[T uint16 | uint32](value *T, fallback T) T {
	if value != nil {
		return *value
	}
	return fallback
}
