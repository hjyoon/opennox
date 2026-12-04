package server

import "strings"

var dialogTypes = []struct {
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
)

func ParseDialogFlags(name string) DialogFlags {
	name = strings.ToUpper(name)
	for _, dialogType := range dialogTypes {
		if dialogType.Name == name {
			return dialogType.Flags
		}
	}
	return 0
}
