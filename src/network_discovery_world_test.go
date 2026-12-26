package opennox

import (
	"encoding/binary"
	"os"
	"os/exec"
	"testing"

	wire "github.com/opennox/libs/noxnet/discover"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDiscoveryRepliesUseTheListeningWorld552A80(t *testing.T) {
	const isolated = "OPENNOX_TEST_DISCOVERY_WORLD"
	if os.Getenv(isolated) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestDiscoveryRepliesUseTheListeningWorld552A80$", "-test.timeout=15s")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated discovery test: %v\n%s", err, out)
		}
		return
	}

	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeArena)
	noxflags.ResetEngine()
	legacy.SetWOLServerRecordReady_69B560(1)
	legacy.SoloQuestSelectionWord_4D6F30 = func() int { return 0 }
	legacy.Sub_43BE50_get_video_mode_id = func() int { return 2 }

	type room struct {
		host          *Server
		name, mapName string
		current, max  byte
		access        server.ServerFlags
		armor         uint32
		mode          noxflags.GameFlag
	}
	first := room{name: "Blue arena", mapName: "bludeath", current: 2, max: 6, access: server.ServerClosed, armor: 0x345, mode: noxflags.GameModeArena}
	second := room{name: "Inferno CTF", mapName: "inferno", current: 1, max: 12, access: server.ServerPrivate, armor: 0x678, mode: noxflags.GameModeCTF}
	for _, r := range []*room{&first, &second} {
		noxServer = nil
		r.host = NewServer(nil, nil, strman.New())
		t.Cleanup(r.host.Close)
		legacy.SelectMapFilenameInWorld_409D70(r.host.Server, r.mapName+".map")
		noxServer = r.host
		legacy.SetServerName_40A440(r.name)
		legacy.SetServerPlayerLimit_409F80(int(r.max))
		r.host.PublishedSettings_62F0D0().AccessFlags = r.access
		record := gameSettingsRecord_416590(server.GameSettingsLiveRecordIndex)
		record.AllowedArmorMask, record.GameFlags = r.armor, uint16(r.mode)
		r.host.GameFlags.Flags_5D53A4 = noxflags.GameHost | r.mode
		for index := range ntype.PlayerInd(r.current) {
			r.host.Players.ResetInd(index).Active = 1
		}
	}

	const token = 0x40302010
	request, err := netmsg.Append([]byte{0, 0}, &wire.MsgDiscover{Token: token})
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]*room{{&first, &second}, {&second, &first}} {
		listening, active := pair[0], pair[1]
		t.Run(listening.name, func(t *testing.T) {
			noxServer = active.host
			legacy.SetCurrentMapFilename_409D70(active.mapName + ".map")
			var reply [256]byte
			n := listening.host.NetStr.OnDiscover(request, reply[:])
			if n < 72 || reply[2] != byte(netmsg.MSG_SERVER_INFO) {
				t.Fatalf("missing server discovery reply: %x", reply[:n])
			}
			var info wire.MsgServerInfo
			if _, err := info.Decode(reply[3:n]); err != nil {
				t.Fatal(err)
			}
			if got := noxflags.GameFlag(info.Flags) & noxflags.GameModeMask; got != listening.mode {
				t.Errorf("advertised mode = %v, want %v", got, listening.mode)
			}
			if info.ServerName != listening.name || info.MapName != listening.mapName ||
				info.PlayersCur != listening.current || info.PlayersMax != listening.max ||
				info.Status2 != byte(listening.access) || info.Token != token ||
				binary.LittleEndian.Uint32(reply[32:]) != listening.armor {
				t.Errorf("reply described %q / %q, %d/%d, access %#x, armor %#x, token %#x",
					info.ServerName, info.MapName, info.PlayersCur, info.PlayersMax, info.Status2,
					binary.LittleEndian.Uint32(reply[32:]), info.Token)
			}
		})
	}
}
