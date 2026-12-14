package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// receiveClientDialogPacket_48EA70 handles server-driven NPC dialog changes
// from the original client packet dispatcher (GAME.EXE PE32 offset 0x08EA70).
func receiveClientDialogPacket_48EA70(data []byte) int {
	if len(data) < 2 {
		return -1
	}
	typ := data[1]
	switch typ {
	case 3:
		if len(data) < 135 {
			return -1
		}
		if nox_client_isConnected() {
			str := strman.ID(alloc.GoStringS(data[2:34]))
			title := alloc.GoString16B(data[34:98])
			snd := sound.ID(binary.LittleEndian.Uint32(data[98:]))
			pic := alloc.GoStringS(data[102:134])
			flags := server.DialogFlags(data[134])
			guiOpenNPCDialogID(title, snd, str, pic, flags)
			if pl := getCurPlayer(); pl != nil {
				legacy.SetPlayerStatus_4174F0(pl, 512)
			}
		}
		return 135
	case 4:
		if nox_client_isConnected() {
			closeNPCDialog_47A1F0()
			if pl := getCurPlayer(); pl != nil {
				legacy.Nox_xxx_playerUnsetStatus_417530(pl, 512)
			}
		}
		return 2
	}
	return -1
}
