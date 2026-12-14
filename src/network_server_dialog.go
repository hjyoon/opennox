package opennox

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// handleDialogPacket_51BAD0 routes MSG_DIALOG requests from GAME.EXE 0051BAD0
// (PE32 offset 0x11BAD0). The close branch calls 00548D30 at 0051C8F0.
func (s *Server) handleDialogPacket_51BAD0(player *server.Player, unit *server.Object, packet []byte) (int, bool) {
	if len(packet) < 2 {
		return 0, false
	}
	typ := packet[1]
	switch typ {
	case 1:
		if len(packet) < 4 {
			return 0, false
		}
		if coopSaveRequested_4DB1B0() {
			return 4, true
		}
		if player.StatusFlags&0x3 != 0 {
			return 4, true
		}
		id := binary.LittleEndian.Uint16(packet[2:])
		if obj := legacy.ObjectFromNetCode_4ECCB0(int(id)); obj != nil {
			s.noxScript.StartNPCDialog_548CD0(unit, obj)
		}
		return 4, true
	case 2:
		if len(packet) < 3 {
			return 0, false
		}
		s.PlayerDialogClose548D30(unit, packet[2], server.PlayerDialogCloseRuntime548D30{
			Unfreeze: func(player *server.Object, force uint32) {
				legacy.Nox_xxx_unitUnFreeze_4E7A60(player, int(force))
			},
			Send: func(recipient byte, packet [2]byte) {
				s.QueueUnsequencedImportantPacket_4E5420(int(recipient), packet[:], nil, 1)
			},
			CallEnd: func(index int32, caller, trigger *server.Object) {
				if err := s.noxScript.CallByIndex(int(index), caller, trigger); err != nil {
					server.ScriptLog.Println(err)
				}
			},
		})
		return 3, true
	}
	return 0, false
}
