package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/memmap"
)

func clientProgressPacket(op netmsg.Op, data []byte) (int, bool) {
	var size int
	switch op {
	case netmsg.MSG_RESET_ABILITIES, netmsg.MSG_REPORT_CREATURE_CMD:
		size = 2
	case netmsg.MSG_REPORT_EXPERIENCE:
		size = 5
	case netmsg.MSG_REPORT_SPELL_AWARD:
		size = 4
	case netmsg.MSG_REPORT_SPELL_STAT:
		size = 6
	case netmsg.MSG_REPORT_ABILITY_AWARD, netmsg.MSG_REPORT_ABILITY_STATE,
		netmsg.MSG_REPORT_ACTIVE_ABILITIES, netmsg.MSG_REPORT_GUIDE_AWARD, netmsg.MSG_CHAPTER_END,
		netmsg.MSG_FX_GENERATING_MAP, netmsg.MSG_FX_ASSEMBLING_MAP, netmsg.MSG_FX_POPULATING_MAP:
		size = 3
	default:
		return 0, false
	}
	if len(data) < size {
		return 0, true
	}
	if op != netmsg.MSG_REPORT_SPELL_STAT && !Nox_client_isConnected() {
		return size, true
	}
	switch op {
	case netmsg.MSG_REPORT_EXPERIENCE:
		*memmap.PtrInt32(0x5D4594, InventoryExperienceOffset_6D7C24) = int32(binary.LittleEndian.Uint32(data[1:5]))
	case netmsg.MSG_REPORT_SPELL_AWARD:
		flags := data[3]
		applyClientSpellReward(int32(data[1]), int32(data[2]), int32(flags&0x7f), int32(flags>>7))
	case netmsg.MSG_REPORT_ABILITY_AWARD:
		flags := data[2]
		clientAbilityReward(int32(data[1]), int32(flags&0x7f), flags&0x80 != 0)
	case netmsg.MSG_REPORT_ABILITY_STATE:
		setClientAbilityAvailability(int32(data[1]), int32(data[2]))
	case netmsg.MSG_REPORT_ACTIVE_ABILITIES:
		setClientAbilityActive(int32(data[1]), int32(data[2]))
	case netmsg.MSG_REPORT_GUIDE_AWARD:
		clientGuideRewardCall45D140(int32(data[1]), int32(data[2]&0x7f))
	case netmsg.MSG_CHAPTER_END:
		Nox_client_lockScreenBriefing_450160(int(data[1]), int(data[2]), 0)
	case netmsg.MSG_RESET_ABILITIES:
		resetClientAbilityAvailability(data[1])
	case netmsg.MSG_REPORT_CREATURE_CMD:
		setSummonCommand_4C1CA0(int32(data[1]))
	case netmsg.MSG_REPORT_SPELL_STAT:
		setClientSpellFlash_460EB0(int32(binary.LittleEndian.Uint32(data[1:5])), data[5])
	default:
		drawMapgenProgress(data[:size])
	}
	return size, true
}
