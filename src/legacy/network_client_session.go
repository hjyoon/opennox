package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const ClientConnectedFlagOffset_69B828 = 0x69B828 - 0x5D4594

// ClientConnectionWord_43C700 reads the full connection word returned by GAME.EXE.
func ClientConnectionWord_43C700() uint32 {
	return memmap.Uint32(0x5D4594, ClientConnectedFlagOffset_69B828)
}

func clientSessionPacketSize(op netmsg.Op) int {
	switch op {
	case netmsg.MSG_RESET_FRIENDS:
		return 1
	case netmsg.MSG_REPORT_ITEM_ENCHANTMENT, netmsg.MSG_SYSOP_RESULT:
		return 2
	case netmsg.MSG_OBJECT_FRIEND_ADD, netmsg.MSG_OBJECT_FRIEND_REMOVE:
		return 3
	case netmsg.MSG_REPORT_BALL_STATUS:
		return server.GameBallStatusPacketSize
	case netmsg.MSG_FX_WHITE_FLASH, netmsg.MSG_FORGET_DRAWABLES:
		return 5
	case netmsg.MSG_REPORT_FLAG_STATUS:
		return server.TeamFlagStatusPacketSize
	case netmsg.MSG_PLAYER_RESPAWN:
		return 9
	default:
		return 0
	}
}

func clientItemEnchantPacket(value byte) {
	enchantment := memmap.PtrUint8(0x5D4594, inventoryItemEnchantmentsOffset_6D7C1C)
	hadLight := *enchantment&ClientItemLightEnchantment != 0
	*enchantment = value
	if !hadLight || *enchantment&ClientItemLightEnchantment != 0 {
		return
	}
	player := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if player != nil && !player.HasEnchant(server.ENCHANT_LIGHT) {
		thing := GetClient().Cli().Things.TypeByInd(int(int32(player.TypeIDVal)))
		if thing != nil {
			player.SetLightIntensity(thing.LightIntensity)
		}
	}
}

func clientSysopResultPacket(success bool) {
	key := "invalidPass"
	if success {
		key = "sysopAccess"
	}
	var text [1024]uint16
	formatWideStringArgs(text[:], loadLocalizedString(key, clientDecodeStringsFile), nil, nil)
	GetConsole().Print(console.ColorRed, alloc.GoString16S(text[:]))
}

// GAME.EXE 0049359D (PE32 file offset 0x9359D) updates the CTF HUD and the flag carrier markers.
func receiveTeamFlagStatus_49359D(packet []byte) {
	flagState := packet[server.TeamFlagStatusPacketStateOffset]
	setCTFHUDStatus_455D80(packet[server.TeamFlagStatusPacketTeamIDOffset], flagState)
	flagMaterialIndex := packet[server.TeamFlagStatusPacketMaterialIndexOffset]
	carrierNetCode := int16(binary.LittleEndian.Uint16(packet[server.TeamFlagStatusPacketCarrierOffset:]))
	updateRankFlagCarrier_4705F0(flagState, flagMaterialIndex, carrierNetCode)
}

// GAME.EXE 004935D4 (PE32 file offset 0x935D4) updates the FlagBall HUD and the ball carrier marker.
func receiveGameBallStatus_4935D4(packet []byte) {
	ballState := packet[server.GameBallStatusPacketStateOffset]
	setFlagBallHUDStatus_456140(ballState)
	carrierNetCode := int16(binary.LittleEndian.Uint16(packet[server.GameBallStatusPacketCarrierOffset:]))
	updateRankBallCarrier_470650(ballState, carrierNetCode)
}

func clientSessionPacket(op netmsg.Op, data []byte) int {
	size := clientSessionPacketSize(op)
	if size == 0 {
		return 0
	}
	if len(data) < size {
		return -1
	}
	if op == netmsg.MSG_FORGET_DRAWABLES {
		if noxflags.HasGame(noxflags.GameOnline) {
			GetClient().DeleteStaleDrawables_45A670(binary.LittleEndian.Uint32(data[1:5]))
		}
		return size
	}
	if !Nox_client_isConnected() {
		return size
	}
	switch op {
	case netmsg.MSG_OBJECT_FRIEND_ADD:
		AddClientFriend_4959F0(uint32(binary.LittleEndian.Uint16(data[1:3]) & 0x7fff))
	case netmsg.MSG_OBJECT_FRIEND_REMOVE:
		RemoveClientFriend_495A20(uint32(binary.LittleEndian.Uint16(data[1:3]) & 0x7fff))
	case netmsg.MSG_RESET_FRIENDS:
		ResetClientFriendList_4959B0()
	case netmsg.MSG_REPORT_ITEM_ENCHANTMENT:
		clientItemEnchantPacket(data[1])
	case netmsg.MSG_FX_WHITE_FLASH:
		requestWorldWhiteFlash_473920()
	case netmsg.MSG_SYSOP_RESULT:
		clientSysopResultPacket(data[1] == 1)
	case netmsg.MSG_REPORT_FLAG_STATUS:
		receiveTeamFlagStatus_49359D(data)
	case netmsg.MSG_REPORT_BALL_STATUS:
		receiveGameBallStatus_4935D4(data)
	case netmsg.MSG_PLAYER_RESPAWN:
		code := binary.LittleEndian.Uint16(data[1:3])
		if noxflags.HasGame(noxflags.GameOnline) && int(code) == ClientPlayerNetCode() {
			GetClient().DeleteStaleDrawables_45A670(binary.LittleEndian.Uint32(data[3:7]))
		}
		if data[8]&1 != 0 {
			GetServer().S().ClientPlayerRespawn417680(lookupPlayerByNetCode417040(uint32(code)), data[7])
		}
	}
	return size
}
