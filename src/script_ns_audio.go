package opennox

import (
	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

func (s noxScriptNS) Music(trackIndex int, volumePercent int) {
	if noxflags.HasGame(noxflags.GameModeCoop) {
		legacy.QueueMusicTrack_43D9B0(uint32(trackIndex), uint32(volumePercent))
	} else {
		s.s.NetMusic(trackIndex, volumePercent)
	}
}

func (s noxScriptNS) MusicPushEvent() {
	if noxflags.HasGame(noxflags.GameModeCoop) {
		legacy.PushScriptMusic_43DA80()
	} else {
		s.s.QueueScriptMusicControl_5164CB(netmsg.MSG_MUSIC_PUSH_EVENT, s.s.noxScript.builtinOffsetTableScanWord_508C92())
	}
}

func (s noxScriptNS) MusicPopEvent() {
	if noxflags.HasGame(noxflags.GameModeCoop) {
		legacy.RestoreScriptMusic_43DAD0()
	} else {
		s.s.QueueScriptMusicControl_5164CB(netmsg.MSG_MUSIC_POP_EVENT, s.s.noxScript.builtinOffsetTableScanWord_508C92())
	}
}

func (s noxScriptNS) MusicEvent() {
	if noxflags.HasGame(noxflags.GameModeCoop) {
		legacy.QueueMusicTrack_43D9B0(0, 0)
	} else {
		s.s.QueueScriptMusicControl_5164CB(netmsg.MSG_MUSIC_EVENT, s.s.noxScript.builtinOffsetTableScanWord_508C92())
	}
}
