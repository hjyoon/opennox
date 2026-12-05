package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerDisconnectClearsOnlyDepartedPeerSlots4DE7C0(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	player := world.Players.NewRaw(21)
	unit, freeUnit := alloc.NewHigh(server.Object{})
	t.Cleanup(freeUnit)
	data, freeData := alloc.NewHigh(server.PlayerUpdateData{})
	t.Cleanup(freeData)
	*unit = server.Object{ObjClass: object.ClassPlayer, NetCode: 21, UpdateData: unsafe.Pointer(data)}
	data.Player, player.PlayerUnit = player, unit

	const departed = 31
	for i := range data.QuestPeerResetWords {
		data.QuestPeerResetWords[i] = 0x12345678
		data.ReportedQuestExtraLives[i] = 0x33
		data.ReportedQuestSilverKey[i] = 0x44
		data.ReportedQuestGoldKey[i] = 0x55
	}
	world.ClearQuestPeerReports_4DE965(departed)
	for i := range data.QuestPeerResetWords {
		state, marker, a, b := uint32(0x12345678), byte(0x33), byte(0x44), byte(0x55)
		if i == departed {
			state, marker, a, b = 0, 0, 0, 0
		}
		if data.QuestPeerResetWords[i] != state || data.ReportedQuestExtraLives[i] != marker ||
			data.ReportedQuestSilverKey[i] != a || data.ReportedQuestGoldKey[i] != b {
			t.Errorf("disconnected state index %d = %#x/%#x/%#x/%#x", i, data.QuestPeerResetWords[i],
				data.ReportedQuestExtraLives[i], data.ReportedQuestSilverKey[i], data.ReportedQuestGoldKey[i])
		}
	}
}
