package opennox

import (
	"strings"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// chatScriptObject_512B90 resolves the speaker before lookup and sends the
// default duration word 0. GAME.EXE PE32 file offset 0x112B90.
func chatScriptObject_512B90(vm noxscript.VM) int {
	script := vm.(*noxScript)
	stringSlot := script.PopU32()
	if speaker := script.PopObject(); speaker != nil {
		emitScriptObjectChat_512BD9(script, speaker, stringSlot, 0, false)
	}
	return 0
}

// chatScriptObjectSeconds_514A80 multiplies the raw seconds DWORD by the
// tick rate at 0085B3FC and sends the low word. GAME.EXE PE32 offset 0x114A80.
func chatScriptObjectSeconds_514A80(vm noxscript.VM) int {
	script := vm.(*noxScript)
	seconds := script.PopU32()
	stringSlot := script.PopU32()
	if speaker := script.PopObject(); speaker != nil {
		duration := uint16(script.s.TickRate() * seconds)
		emitScriptObjectChat_512BD9(script, speaker, stringSlot, duration, false)
	}
	return 0
}

// chatScriptObjectFrames_514B10 sends the low frame word and tests for a
// voice filename before the co-op gate. GAME.EXE PE32 file offset 0x114B10.
func chatScriptObjectFrames_514B10(vm noxscript.VM) int {
	script := vm.(*noxScript)
	duration := uint16(script.PopU32())
	stringSlot := script.PopU32()
	if speaker := script.PopObject(); speaker != nil {
		emitScriptObjectChat_512BD9(script, speaker, stringSlot, duration, true)
	}
	return 0
}

// emitScriptObjectChat_512BD9 dispatches the packet before the optional voice
// request. GAME.EXE PE32 file offset 0x112BD9.
func emitScriptObjectChat_512BD9(script *noxScript, speaker *server.Object, stringSlot uint32, duration uint16, requireVoiceFile bool) {
	message := lookupClassicScriptText_40F1D0(script.s, script.GetString(stringSlot))
	script.s.SendClassicObjectChat_528AC0(speaker, message.Str, duration)
	voiceFile, _, _ := strings.Cut(message.Str2, "\x00")
	if (!requireVoiceFile || voiceFile != "") && noxflags.HasGame(noxflags.GameModeCoop) {
		legacy.Dialogs.QueueDialogFile_44D900(voiceFile, 100)
	}
}

// clearScriptObjectChat_514BB0 broadcasts removal for a resolved speaker.
// GAME.EXE PE32 file offset 0x114BB0.
func clearScriptObjectChat_514BB0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	if speaker := script.PopObject(); speaker != nil {
		server.DestroyObjectChat_528D00(speaker, script.s.OutboundObjectChatRuntime())
	}
	return 0
}

// clearAllScriptObjectChats_514BD0 dispatches the reserved all-chat removal
// packet. GAME.EXE PE32 file offset 0x114BD0.
func clearAllScriptObjectChats_514BD0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return int(server.DestroyEveryChatRaw528D60(script.s.OutboundObjectChatRuntime()))
}
