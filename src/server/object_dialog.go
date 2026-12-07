package server

import (
	"encoding/binary"
	"strings"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// GAME.EXE 005CD118 holds the dialog mode names and one-byte mask values.
var dialogTypes_5CD118 = [...]struct {
	Name  string
	Flags DialogFlags
}{
	{Name: "NORMAL", Flags: 0x0},
	{Name: "YESNO", Flags: DialogYesNo},
	{Name: "NEXT", Flags: DialogNext},
	{Name: "YESNONEXT", Flags: DialogYesNo | DialogNext},
}

type DialogFlags uint32

const (
	DialogYesNo DialogFlags = 0x1 // Checked at 00479E07.
	DialogNext  DialogFlags = 0x2 // Selects the Next label in 00479D30.

	objectXStatusScriptDialog_548CC0 = 0x10 // GAME.EXE 00548CC0 sets the ready dialog flag.
	dialogPortraitNameBytes_548E83   = 32   // Bytes reserved for the portrait in MSG_DIALOG.
)

func ParseDialogFlags(name string) DialogFlags {
	return ParseClassicDialogFlags_548F70(strings.ToUpper(name))
}

// ParseClassicDialogFlags_548F70 compares the original mode strings exactly.
// GAME.EXE PE32 file offset 0x148F70.
func ParseClassicDialogFlags_548F70(name string) DialogFlags {
	for _, dialogType := range dialogTypes_5CD118 {
		if dialogType.Name == name {
			return dialogType.Flags
		}
	}
	return 0
}

// dialogPortraitName_514E63 reads the 32-byte name across the two existing
// native fields. PE32 +0x858 and +0x859 hold the last two name bytes.
func (update *MonsterUpdateData) dialogPortraitName_514E63() [dialogPortraitNameBytes_548E83]byte {
	var name [dialogPortraitNameBytes_548E83]byte
	offset := copy(name[:], update.DialogPortraitBuf[:])
	binary.LittleEndian.PutUint16(name[offset:], uint16(update.DialogPortraitTailWord))
	return name
}

func (update *MonsterUpdateData) setDialogPortraitName_514E63(name string) {
	portrait := update.dialogPortraitName_514E63()
	name, _, _ = strings.Cut(name, "\x00")
	alloc.StrCopyZero(portrait[:], name)
	tail := copy(update.DialogPortraitBuf[:], portrait[:])
	update.DialogPortraitTailWord = update.DialogPortraitTailWord&0xFFFF0000 | uint32(binary.LittleEndian.Uint16(portrait[tail:]))
}
