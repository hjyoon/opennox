package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

const serverRulesPublishIntervalSeconds = 60

var (
	serverOptionsDirty_6D3DA4 int32
	// GAME.EXE 004DF042 compares all 58 bytes of the previous record.
	lastPublishedServerGUISettings_751FE2 [server.SettingsRecordSizePE32]byte
)

// SetServerOptionsDirty_459D50 stores the signed 32-bit pending options word.
func SetServerOptionsDirty_459D50(value int) {
	serverOptionsDirty_6D3DA4 = int32(value)
}

func ServerOptionsDirty_459D60() int {
	return int(serverOptionsDirty_6D3DA4)
}

// InitServerRulesPublishFrame_43E299 schedules the first publication from frame zero.
func InitServerRulesPublishFrame_43E299(s *server.Server) {
	s.NextServerRulesPublishFrame_69BAA4 = s.SecToFrames(serverRulesPublishIntervalSeconds)
}

// PublishPendingServerSettings_43E3B5 handles urgent changes before periodic rule publication.
func PublishPendingServerSettings_43E3B5(s *server.Server, menuActive bool) {
	if menuActive || !noxflags.HasGame(noxflags.GameOnline) {
		return
	}
	if ServerSettingsDirty_40A680() != 0 {
		BroadcastGameSettings_4DEF00()
		ClearServerSettingsDirty_40A690()
	} else if ServerOptionsDirty_459D60() != 0 && !noxflags.HasGame(noxflags.GameMapChangePending|noxflags.GameMapDownloadPending) {
		if ServerOptionsOpen_459DA0() != 0 {
			publishChangedServerGUISettings_4DF020()
		}
		SetServerOptionsDirty_459D50(0)
	}
	if s.Frame() >= s.NextServerRulesPublishFrame_69BAA4 {
		RefreshGameSettings_4161E0()
		PublishUpdatedWOLRules_416690()
		interval := s.SecToFrames(serverRulesPublishIntervalSeconds)
		s.NextServerRulesPublishFrame_69BAA4 = s.Frame() + interval
	}
}

func publishChangedServerGUISettings_4DF020() int32 {
	// Empty GUI fields preserve the values saved in the options record.
	settings := *(*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
	status := readServerGUISettings_459AA0(&settings)
	return publishServerGUISettingsDelta_4DF020(&settings, status)
}

func publishServerGUISettingsDelta_4DF020(settings *server.GameSettingsRecord, status int32) int32 {
	serializedSettings := settings.PE32Bytes()
	if serializedSettings == lastPublishedServerGUISettings_751FE2 {
		return status
	}
	world := GetServer().S()
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		if player.Index() != server.HostPlayerIndex {
			sendServerGUISettings_4DD9B0(server.GameSettingsOptionsRecordIndex, serializedSettings, player.Index())
		}
	}
	lastPublishedServerGUISettings_751FE2 = serializedSettings
	return 0
}

func sendServerGUISettings_4DD9B0(recordIndex byte, record [server.SettingsRecordSizePE32]byte, recipient int) int {
	packet := [server.ServerGUISettingsPacketSize]byte{byte(netmsg.MSG_UPDATE_GUI_GAME_SETTINGS)}
	packet[server.ServerGUISettingsIndexOffset] = recordIndex
	copy(packet[server.ServerGUISettingsRecordOffset:], record[:])
	return QueueImportantPacket_4E5030(recipient, packet[:], nil, 0, server.ImportantPacketSequenced)
}

func SendServerGUISettings_4DD9B0(recordIndex int, settings *server.GameSettingsRecord, recipient int) {
	sendServerGUISettings_4DD9B0(byte(recordIndex), settings.PE32Bytes(), recipient)
}
