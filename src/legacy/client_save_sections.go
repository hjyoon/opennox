package legacy

import (
	"fmt"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
)

type clientSaveSectionIdentities struct {
	quickbar, fileInfo, music unsafe.Pointer
}

func clientSaveHeaderIO(cf *cryptfile.CryptFile, index int) error {
	switch index {
	case 0:
		return Sub_41C280(cf)
	case 1:
		return Nox_xxx_parseFileInfoData_41C3B0(cf)
	case 2:
		return SaveMusicSection_41C780(cf)
	default:
		return fmt.Errorf("unknown client save section %d", index)
	}
}
