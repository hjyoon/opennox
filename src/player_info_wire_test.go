package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"reflect"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/xwis"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func playerInfoPacketFixture(t *testing.T) server.PlayerInfo {
	t.Helper()
	var info server.PlayerInfo
	info.SetName("Wire Player")
	info.SetSpeedStat(0x11223344)
	info.SetStrength(0x55667788)
	info.SetMaxMana(0x99aabbcc)
	info.SetMaxHealth(0xddeeff00)
	info.SetPlayerClass(player.Wizard)
	info.SetIsFemale(1)
	info.Colors = server.PlayerColors{
		Hair:     types.RGB{R: 1, G: 2, B: 3},
		Skin:     types.RGB{R: 4, G: 5, B: 6},
		Mustache: types.RGB{R: 7, G: 8, B: 9},
		Goatee:   types.RGB{R: 10, G: 11, B: 12},
		Beard:    types.RGB{R: 13, G: 14, B: 15},
		Pants:    16,
		Shirt1:   17,
		Shirt2:   18,
		Shoes1:   19,
		Shoes2:   20,
	}
	info.AppearanceReservedByte = 21
	info.SetNameSuff(" 2")
	return info
}

func TestPlayerOptsUsesPackedPlayerInfoWire(t *testing.T) {
	want := PlayerOpts{
		Info:            playerInfoPacketFixture(t),
		Screen:          image.Pt(-12345, 67890),
		Serial:          "SERIAL-123",
		WOLLoginName:    "profile",
		PrivateTeamID:   -987654,
		PrivateTeamName: "slot",
		JoinFlags:       0xa5,
	}
	data, err := want.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 153 {
		t.Fatalf("player opts size = %d, want 153", len(data))
	}
	infoWire, err := want.Info.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data[:server.PlayerInfoWireSize], infoWire) {
		t.Fatalf("player info prefix = % x, want % x", data[:server.PlayerInfoWireSize], infoWire)
	}
	var got PlayerOpts
	if err := got.UnmarshalBinary(data); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip = %#v, want %#v", got, want)
	}
	data[0] ^= 0xff
	gotWire, err := got.Info.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotWire, infoWire) {
		t.Fatal("decoded player options alias the source packet")
	}
	if err := got.UnmarshalBinary(data[:152]); err == nil {
		t.Fatal("short player options packet was accepted")
	}
}

func TestWestwoodPlayerOptionsUseNarrowSquadAbbreviation(t *testing.T) {
	for _, tc := range []struct {
		field string
		want  string
	}{
		{"", ""},
		{"Brin", "Brin"},
		{"ABCD12345", "ABCD12345"},
		{"IX\x00padding", "IX"},
		{"\x7f\x80\xe9\xff", "\x7f\u0080éÿ"},
		{"s\x00l\x00o\x00t\x00\x00\x00", "s"},
		{"0123456789", "012345678"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			options := PlayerOpts{Info: playerInfoPacketFixture(t), PrivateTeamID: 17, JoinFlags: 0x81}
			packet, err := options.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			copy(packet[0x8e:0x98], tc.field)
			var decoded PlayerOpts
			if err := decoded.unmarshalClientOptions(packet, player.InputWireWestwood); err != nil {
				t.Fatal(err)
			}
			if decoded.PrivateTeamName != tc.want || decoded.PrivateTeamID != 17 || decoded.JoinFlags != 0x81 {
				t.Fatalf("team field % x decoded to %q, %d, flags %#x", tc.field, decoded.PrivateTeamName,
					decoded.PrivateTeamID, decoded.JoinFlags)
			}
		})
	}
}

func TestWestwoodPlayerOptionsMarkNarrowSquadTagInReplay(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	defer world.Close()
	host := &Server{Server: world}
	host.srvReg.westwood.account = &xwis.Client{}
	oldEngine, oldGame, oldWriter := noxflags.GetEngine(), noxflags.GetGame(), replay.recordingWriter
	oldServer := noxServer
	noxServer = host
	t.Cleanup(func() {
		noxServer = oldServer
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngine)
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		replay.recordingWriter = oldWriter
	})
	noxflags.UnsetGame(noxflags.GameModeQuest)
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	var record bytes.Buffer
	replay.recordingWriter = &record
	// A Quest character on a non-Quest server stops at the acceptance gate.
	// The packet's encoding must already have been recorded there.
	options := PlayerOpts{Info: playerInfoPacketFixture(t), PrivateTeamID: 17, JoinFlags: 0x80}
	options.setWestwoodSquadAbbrev("Brin")
	wire, err := options.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	packet := append([]byte{byte(netmsg.MSG_CLIENT_ACCEPT)}, wire...)
	if !host.processClientPacketWithTrace(0, packet, player.InputWireOpenNox, nil) {
		t.Fatal("client accept was not handled")
	}
	if got := record.Bytes(); len(got) != 10+len(packet) || got[4] != replayOpWestwoodClientPacket || !bytes.Equal(got[10:], packet) {
		t.Fatalf("recorded packet = % x, want Westwood accept and its original bytes", got)
	}
}

func TestPlayerOptionsRejectIncompleteBody(t *testing.T) {
	if result := new(Server).newPlayerFromPacket(0, nil, player.InputWireWestwood); result != 0 {
		t.Fatalf("incomplete player options returned %d, want rejection", result)
	}
}

func TestNewPlayerPacketBoundsPackedFields(t *testing.T) {
	deathCount := int32(-2345)
	pl := &server.Player{
		NetCodeVal:    0x9234,
		Score:         -1234,
		DeathCount:    uint32(deathCount),
		ArmorEquip:    0x11223344,
		WeaponEquip:   0x55667788,
		TreasureCount: 0x1aa,
		TreasureGoal:  0x2bb,
		JoinPhase:     3,
		StatusFlags:   0xffffffff,
	}
	*pl.Info() = playerInfoPacketFixture(t)
	pl.SetWOLLoginName("ABCDEFGHIJK")
	var packet [132]byte
	for i := range packet {
		packet[i] = 0xcc
	}
	encodeNewPlayerAnnouncement_4DDA90(packet[:], pl)
	if packet[0] != 45 {
		t.Fatalf("opcode = %#x, want 45", packet[0])
	}
	if got := binary.LittleEndian.Uint16(packet[1:3]); got != 0x9234 {
		t.Fatalf("net code = %#x, want 0x9234", got)
	}
	infoWire, err := pl.Info().MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(packet[3:100], infoWire) {
		t.Fatalf("player info = % x, want % x", packet[3:100], infoWire)
	}
	if got := int16(binary.LittleEndian.Uint16(packet[100:102])); got != -1234 {
		t.Fatalf("lessons = %d, want -1234", got)
	}
	if got := int16(binary.LittleEndian.Uint16(packet[102:104])); got != -2345 {
		t.Fatalf("death count word = %d, want -2345", got)
	}
	if got := binary.LittleEndian.Uint32(packet[104:108]); got != 0x11223344 {
		t.Fatalf("armor = %#x, want 0x11223344", got)
	}
	if got := binary.LittleEndian.Uint32(packet[108:112]); got != 0x55667788 {
		t.Fatalf("weapon = %#x, want 0x55667788", got)
	}
	if got := binary.LittleEndian.Uint32(packet[112:116]); got != 0x423 {
		t.Fatalf("flags = %#x, want 0x423", got)
	}
	if packet[116] != 0xaa || packet[117] != 0xbb || packet[118] != 1 {
		t.Fatalf("status bytes = % x, want aa bb 01", packet[116:119])
	}
	if got, want := packet[119:129], []byte{'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 0}; !bytes.Equal(got, want) {
		t.Fatalf("profile field = % x, want % x", got, want)
	}
	if got := packet[129:]; !bytes.Equal(got, []byte{0xcc, 0xcc, 0xcc}) {
		t.Fatalf("bytes after packet changed: % x", got)
	}
}
