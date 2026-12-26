package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

const serverRulesPublishIntervalSeconds = 60

var standaloneServerOptionsPublication server.ServerOptionsPublicationState

func serverOptionsPublicationState(world *server.Server) *server.ServerOptionsPublicationState {
	if world == nil {
		return &standaloneServerOptionsPublication
	}
	return &world.OptionsPublication
}

// SetServerOptionsDirty_459D50 stores the signed 32-bit pending options word.
func SetServerOptionsDirty_459D50(value int) {
	serverOptionsPublicationState(activeGameSettingsWorld()).Pending_6D3DA4 = int32(value)
}

func ServerOptionsDirty_459D60() int {
	return int(serverOptionsPublicationState(activeGameSettingsWorld()).Pending_6D3DA4)
}

// InitServerRulesPublishFrame_43E299 schedules the first publication from frame zero.
func InitServerRulesPublishFrame_43E299(s *server.Server) {
	s.NextServerRulesPublishFrame_69BAA4 = s.SecToFrames(serverRulesPublishIntervalSeconds)
}

// PublishPendingServerSettings_43E3B5 handles urgent changes before periodic rule publication.
// The options window and the Westwood publisher use the active game.
func PublishPendingServerSettings_43E3B5(s *server.Server, menuActive bool) {
	if menuActive || !noxflags.HasGame(noxflags.GameOnline) || s != activeGameSettingsWorld() {
		return
	}
	state := &s.OptionsPublication
	if *serverRuleDirtyWordInWorld_5D5360(s) != 0 {
		BroadcastGameSettings_4DEF00()
		ClearServerSettingsDirtyInWorld_40A690(s)
	} else if state.Pending_6D3DA4 != 0 && !noxflags.HasGame(noxflags.GameMapChangePending|noxflags.GameMapDownloadPending) {
		if ServerOptionsOpen_459DA0() != 0 {
			importantQueue.publishChangedServerGUISettings_4DF020(s)
		}
		state.Pending_6D3DA4 = 0
	}
	if s.Frame() >= s.NextServerRulesPublishFrame_69BAA4 {
		RefreshGameSettings_4161E0()
		PublishUpdatedWOLRules_416690()
		interval := s.SecToFrames(serverRulesPublishIntervalSeconds)
		s.NextServerRulesPublishFrame_69BAA4 = s.Frame() + interval
	}
}

func (q *ImportantPacketQueue) publishChangedServerGUISettings_4DF020(world *server.Server) int32 {
	// Empty GUI fields preserve the values saved in the options record.
	settings := *GameSettingsRecordInWorld_416590(world, server.GameSettingsOptionsRecordIndex)
	status := readServerGUISettings_459AA0(&settings)
	return q.publishServerGUISettingsDelta_4DF020(world, &settings, status)
}

func (q *ImportantPacketQueue) publishServerGUISettingsDelta_4DF020(world *server.Server, settings *server.GameSettingsRecord, status int32) int32 {
	state := serverOptionsPublicationState(world)
	serializedSettings := settings.PE32Bytes()
	if serializedSettings == state.Previous_751FE2 {
		return status
	}
	if world != nil {
		for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
			if player.Index() != server.HostPlayerIndex {
				q.sendServerGUISettings_4DD9B0(server.GameSettingsOptionsRecordIndex, serializedSettings, player.Index())
			}
		}
	}
	state.Previous_751FE2 = serializedSettings
	return 0
}

func (q *ImportantPacketQueue) sendServerGUISettings_4DD9B0(recordIndex byte, record [server.SettingsRecordSizePE32]byte, recipient int) int {
	packet := [server.ServerGUISettingsPacketSize]byte{byte(netmsg.MSG_UPDATE_GUI_GAME_SETTINGS)}
	packet[server.ServerGUISettingsIndexOffset] = recordIndex
	copy(packet[server.ServerGUISettingsRecordOffset:], record[:])
	return q.Queue_4E5030(recipient, packet[:], nil, 0, server.ImportantPacketSequenced)
}

func SendServerGUISettings_4DD9B0(recordIndex int, settings *server.GameSettingsRecord, recipient int) {
	importantQueue.sendServerGUISettings_4DD9B0(byte(recordIndex), settings.PE32Bytes(), recipient)
}

// SendJoiningPlayerGUISettings_4DD8D2 sends the host's options to a remote joiner.
func (q *ImportantPacketQueue) SendJoiningPlayerGUISettings_4DD8D2(world *server.Server, player *server.Player) {
	var visibleSettings server.GameSettingsRecord
	settings := &visibleSettings
	if q.world == nil && ServerOptionsOpen_459DA0() != 0 {
		readServerGUISettings_459AA0(settings)
	} else {
		settings = GameSettingsRecordInWorld_416590(world, server.GameSettingsOptionsRecordIndex)
	}
	q.sendServerGUISettings_4DD9B0(server.GameSettingsOptionsRecordIndex, settings.PE32Bytes(), player.Index())
}
