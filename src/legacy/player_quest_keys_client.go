package legacy

import "github.com/opennox/opennox/v1/server"

// Nox_client_playerQuestKeysReceived reads the bytes written by the actual
// F0/22 and F0/23 client decoder. The player owns both received key bytes.
func Nox_client_playerQuestKeysReceived(player *server.Player) [2]byte {
	if player == nil {
		return [2]byte{}
	}
	value := player.QuestClientKeys
	return [2]byte{byte(value), byte(value >> 8)}
}

func setPlayerQuestKeyReceived(player *server.Player, subtype, value byte) {
	shift := (subtype - 22) * 8
	mask := uint32(255) << shift
	player.QuestClientKeys = player.QuestClientKeys&^mask | uint32(value)<<shift
}
