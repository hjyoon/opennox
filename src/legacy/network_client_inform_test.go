package legacy

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

type clientInformTestServer struct {
	Server
	core *server.Server
}

func (s clientInformTestServer) S() *server.Server { return s.core }

type clientInformTestPrinter struct {
	lines []string
}

func (p *clientInformTestPrinter) Print(_ console.Color, line string) {
	p.lines = append(p.lines, line)
}

func (p *clientInformTestPrinter) Printf(color console.Color, format string, args ...any) {
	p.Print(color, fmt.Sprintf(format, args...))
}

func TestClientInformUsesFullTeamAndMaterialWords(t *testing.T) {
	const playerNetCode = 0xF1234567
	path := filepath.Join(t.TempDir(), "strings.json")
	const strings = `{"entries":[
		{"id":"guimsg.c:systemmsg","vals":[{"str":"[%s]"}]},
		{"id":"modifier.db:MaterialTeamRedDesc","vals":[{"str":"Red"}]},
		{"id":"team.c:NoTeam","vals":[{"str":"No team"}]},
		{"id":"objcoll.c:FlagCaptureNotice","vals":[{"str":"%s captured %s."}]},
		{"id":"objcoll.c:FlagBallNotice","vals":[{"str":"%s scored for %s."}]},
		{"id":"pickup.c:PickUpCrown","vals":[{"str":"%s took the Crown."}]},
		{"id":"pickup.c:PickUpTeamCrown","vals":[{"str":"%s took the Crown for %s."}]}
	]}`
	if err := os.WriteFile(path, []byte(strings), 0600); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	core := server.New(nil, console.NewMultiPrinter(), sm)
	t.Cleanup(core.Close)
	player := core.Players.ByIndRaw(2)
	player.Active, player.NetCodeVal = 1, playerNetCode
	player.SetName("Rin")
	team := core.Teams.Create(7)
	team.SetNameAndMode_418800("Harbor", 0)

	previousServer, previousConsole, previousSound := GetServer, GetConsole, ClientPlaySoundSpecial
	previousFrame, previousTickRate := gameFrameHook, gameFPSHook
	previousIndex, previousSources := clientItemStorageNative.newestCenterMessageSlot_69DF1C, centerMessageSources
	slots := memmap.PtrT[[centerMessageSlotCount]centerMessageSlot](centerMessageBase, centerMessageSlotsOffset_69D790)
	previousSlots := *slots
	t.Cleanup(func() {
		GetServer, GetConsole, ClientPlaySoundSpecial = previousServer, previousConsole, previousSound
		gameFrameHook, gameFPSHook = previousFrame, previousTickRate
		clientItemStorageNative.newestCenterMessageSlot_69DF1C, centerMessageSources = previousIndex, previousSources
		*slots = previousSlots
	})
	printer := new(clientInformTestPrinter)
	sink := console.New(printer)
	GetServer = func() Server { return clientInformTestServer{core: core} }
	GetConsole = func() *console.Console { return sink }
	gameFrameHook = core.Frame
	gameFPSHook = core.TickRate
	var played []sound.ID
	ClientPlaySoundSpecial = func(id sound.ID, volume int) {
		if volume != 100 || len(printer.lines) != 1 {
			t.Errorf("sound volume = %d, visible messages = %d, want 100 and 1 before playback", volume, len(printer.lines))
		}
		played = append(played, id)
	}

	for _, tc := range []struct {
		name    string
		subtype uint8
		value   uint32
		text    string
		soundID sound.ID
	}{
		{"flag material 1", server.InformFlagCaptured, 1, "[Rin captured Red.]", sound.SoundFlagCapture},
		{"flag material 257", server.InformFlagCaptured, 257, "[Rin captured No team.]", sound.SoundFlagCapture},
		{"goal team 7", server.InformFlagBallGoal, 7, "[Rin scored for Harbor.]", 0},
		{"goal team 263", server.InformFlagBallGoal, 263, "", 0},
		{"crown team 7", server.InformCrownPickedUp, 7, "[Rin took the Crown for Harbor.]", 0},
		{"crown team 263", server.InformCrownPickedUp, 263, "[Rin took the Crown.]", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			printer.lines, played = nil, nil
			packet := server.EncodeInformTwoValues(tc.subtype, playerNetCode, tc.value)
			if consumed := Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, netmsg.MSG_INFORM, packet[:]); consumed != len(packet) {
				t.Fatalf("consumed %d bytes, want %d", consumed, len(packet))
			}
			if tc.text == "" && len(printer.lines) != 0 || tc.text != "" && (len(printer.lines) != 1 || printer.lines[0] != tc.text) {
				t.Errorf("announcements = %q, want %q", printer.lines, tc.text)
			}
			if tc.soundID == 0 && len(played) != 0 || tc.soundID != 0 && (len(played) != 1 || played[0] != tc.soundID) {
				t.Errorf("played = %v, want sound %d", played, tc.soundID)
			}
		})
	}
}
