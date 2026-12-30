package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
)

type clientSaveSectionIdentities struct {
	quickbar, fileInfo, music unsafe.Pointer
}

// GAME.EXE 00594A80, PE32 file offset 0x194A80. The append pass at
// 0041A286 uses this order and the header readers use the same callbacks.
var clientSaveSections = [...]struct {
	id       uint32
	name     string
	transfer func(*cryptfile.CryptFile) error
}{
	{7, "GUI Data", TransferSaveQuickbar_41C280},
	{clientSaveInfoSectionID, "File Info Data", TransferSaveFileInfo_41C3B0},
	{12, "Music Data", SaveMusicSection_41C780},
}

// Both 0041A291 and 0041CF42 finalize the section before checking the
// transfer callback's result.
func writeClientSaveSectionPayload(cf *cryptfile.CryptFile, transfer func(*cryptfile.CryptFile) error) error {
	cf.SectionStart()
	err := transfer(cf)
	cf.SectionEnd()
	return err
}

// AppendClientPlayerSaveSections_41A286 writes the client section payloads.
// GAME.EXE PE32 file offset 0x1A286.
func AppendClientPlayerSaveSections_41A286(cf *cryptfile.CryptFile) (string, error) {
	for _, section := range clientSaveSections {
		cf.WriteU32(section.id)
		if err := writeClientSaveSectionPayload(cf, section.transfer); err != nil {
			return section.name, err
		}
	}
	return "", nil
}
