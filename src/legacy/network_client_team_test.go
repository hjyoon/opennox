package legacy

import (
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func teamPacketTestWorld(t *testing.T) *server.Server {
	t.Helper()
	core := server.New(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(core.Close)

	oldServer, oldConnected, oldRoster := GetServer, Nox_client_isConnected, serverWindows.players
	oldGameFlags, oldGameplayFlags := noxflags.GetGame(), noxflags.GetGamePlay()
	t.Cleanup(func() {
		GetServer, Nox_client_isConnected, serverWindows.players = oldServer, oldConnected, oldRoster
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldGameplayFlags)
	})
	noxflags.ResetGame()
	noxflags.UnsetGamePlay(noxflags.GetGamePlay())
	GetServer = func() Server { return clientInformTestServer{core: core} }
	Nox_client_isConnected = func() bool { return true }
	serverWindows.players = nil
	return core
}

func TestTeamDescriptorAppliesColorAndKeepsSlot(t *testing.T) {
	core := teamPacketTestWorld(t)
	first, second := core.Teams.Create(7), core.Teams.Create(11)
	descriptor := [teamDescriptorHeaderSize]byte{byte(netmsg.MSG_TEAM_MSG), teamMessageDescribe}
	binary.LittleEndian.PutUint32(descriptor[teamMessageTeamIDOffset:], 7)
	binary.LittleEndian.PutUint32(descriptor[teamDescriptorScoreOffset:], 12)
	descriptor[teamDescriptorColorOffset] = byte(server.TeamOrange)
	if n := receiveTeamMessage_492F3C(descriptor[:]); n != len(descriptor) {
		t.Fatalf("descriptor consumed %d bytes, want %d", n, len(descriptor))
	}
	if first.ColorInd != server.TeamOrange || first.Ind() != 1 {
		t.Fatalf("team color and slot = %d/%d, want %d/1", first.ColorInd, first.Ind(), server.TeamOrange)
	}
	if core.Teams.Next(first) != second {
		t.Fatal("team iterator lost the next active slot")
	}
	palette := memmap.PtrT[[10][8]byte](0x587000, serverRosterTeamColorTableOffset_5A67C8)
	previousPalette := *palette
	t.Cleanup(func() { *palette = previousPalette })
	palette[server.TeamRed][0], palette[server.TeamOrange][0] = 7, 14
	if color := serverRosterTeamColor_457120(first); color != 14 {
		t.Errorf("orange roster color = %d, want GAME.EXE table value 14", color)
	}

	score := server.EncodeTeamScoreReport_419090(7, 30)
	binary.LittleEndian.PutUint32(score[server.TeamScoreReportIDOffset:], 263)
	if n := receiveTeamMessage_492F3C(score[:]); n != len(score) || first.Score != 12 {
		t.Fatalf("unmatched team ID 263 consumed %d bytes and set score %d, want %d and 12", n, first.Score, len(score))
	}
	binary.LittleEndian.PutUint32(score[server.TeamScoreReportIDOffset:], 7)
	if n := receiveTeamMessage_492F3C(score[:]); n != len(score) || first.Score != 30 {
		t.Errorf("team ID 7 consumed %d bytes and set score %d, want %d and 30", n, first.Score, len(score))
	}
}

func TestServerOptionsPublishColorOfTeamInFirstFreeSlot(t *testing.T) {
	core := teamPacketTestWorld(t)
	temporary := core.Teams.Create(7)
	existing := core.Teams.Create(11)
	temporary.Reset()
	core.Teams.ActiveCnt--

	draft := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	previousDraft := *draft
	*draft = server.GameSettingsRecord{GameFlags: uint16(noxflags.GameModeFlagBall)}
	t.Cleanup(func() { *draft = previousDraft })

	var published []byte
	runtime := teamEntriesDefaults417CF0
	runtime.Send = func(data unsafe.Pointer, length int) {
		published = append(published, unsafe.Slice((*byte)(data), length)...)
	}
	t.Cleanup(pushTeamEntriesRuntime417CF0(&runtime))
	finishServerOptionApply_459150()

	created := core.Teams.First()
	if len(published) < teamDescriptorHeaderSize || published[teamDescriptorColorOffset] != byte(server.TeamBlue) {
		t.Fatalf("published team descriptor = %x, want blue material at offset 0x10", published)
	}
	if created == nil || created.Ind() != 1 || created.ColorInd != server.TeamBlue || core.Teams.Next(created) != existing {
		t.Fatal("initializing the blue team changed its physical slot or the existing team order")
	}
}
