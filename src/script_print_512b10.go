package opennox

import (
	"strings"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// printScriptLine_512B10 looks up the line only for a player caller and
// reloads the caller before sending. GAME.EXE PE32 file offset 0x112B10.
func printScriptLine_512B10(vm noxscript.VM) int {
	script := vm.(*noxScript)
	stringSlot := script.PopU32()
	if caller := script.Caller(); caller != nil && caller.Class().Has(object.ClassPlayer) {
		message := lookupClassicScriptText_40F1D0(script.s, script.GetString(stringSlot))
		legacy.Nox_xxx_netSendLineMessage_4D9EB0(script.Caller(), formatScriptPrintText_5677C0(message.Str))
	}
	return 0
}

// broadcastScriptLine_512B60 looks up and formats the text before traversing
// the player slots. GAME.EXE PE32 file offset 0x112B60.
func broadcastScriptLine_512B60(vm noxscript.VM) int {
	script := vm.(*noxScript)
	message := lookupClassicScriptText_40F1D0(script.s, script.PopString())
	legacy.BroadcastLineMessage_4D9FD0(formatScriptPrintText_5677C0(message.Str))
	return 0
}

// formatScriptPrintText_5677C0 handles percent escapes in the classic
// print calls, which supply no formatting operands. Operand directives are
// kept as text. GAME.EXE PE32 file offset 0x1677C0.
func formatScriptPrintText_5677C0(text string) string {
	text, _, _ = strings.Cut(text, "\x00")
	if !strings.ContainsRune(text, '%') {
		return text
	}
	var output strings.Builder
	output.Grow(len(text))
	for {
		literal, suffix, hasPercent := strings.Cut(text, "%")
		output.WriteString(literal)
		if !hasPercent {
			return output.String()
		}
		directive := strings.TrimLeft(suffix, "-+ #0123456789.")
		if directive == "" {
			return output.String()
		}
		switch {
		case directive[0] == '%':
			output.WriteByte('%')
			text = directive[1:]
		case strings.ContainsRune("*cCdiouxXeEfgGnpSsZhIlLw", rune(directive[0])):
			output.WriteByte('%')
			text = suffix
		default:
			text = directive
		}
	}
}
