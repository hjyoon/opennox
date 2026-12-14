package legacy

import (
	"fmt"
	"io"
	"unsafe"

	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const (
	savePreviewFileNameDefaultOffset_655304 = 527728 // GAME.EXE 0x41A006 reads the default first byte of the file name.
)
const (
	clientSaveSectionCount              = len(clientSaveSections)
	clientSaveSectionTableOffset_594A80 = 55936 // GAME.EXE 0x41A505 starts the table here.
	clientSaveSectionDescriptorSize     = 12    // PE32 label +0, section ID +4, transfer function +8.
	clientSaveInfoSectionID             = 1
	packedClientSaveInfoSize            = int(unsafe.Offsetof(server.SaveGameInfo{}.Stage)) + 1
)

func clientSaveSectionEntry(index int) (id uint32, present bool) {
	offset := clientSaveSectionTableOffset_594A80 + uintptr(index)*clientSaveSectionDescriptorSize
	return memmap.Uint32(0x587000, offset+4), memmap.Uint32(0x587000, offset) != 0
}

func readSaveSectionHeader(cf *cryptfile.CryptFile) (id uint32, size int64, err error) {
	id, err = cf.ReadU32()
	if err != nil || id == 0 {
		return id, 0, err
	}
	raw, err := cf.ReadAlignedU32()
	return id, int64(int32(raw)), err
}

func copyClientSavePath(buf []byte, path string) error {
	if len(path) >= len(buf) {
		return fmt.Errorf("player save path requires %d bytes", len(path)+1)
	}
	buf[copy(buf, path)] = 0
	return nil
}

func readPlayerSavePreview(path string, output unsafe.Pointer) error {
	record := (*[packedClientSaveInfoSize]byte)(output)
	const fileNameOffset = 1028 // PE32 save info record +0x404.
	record[fileNameOffset] = memmap.Uint8(0x5D4594, savePreviewFileNameDefaultOffset_655304)
	if err := cryptfile.OpenGlobal(path, cryptfile.ReadOnly, crypt.SaveKey); err != nil {
		return err
	}
	defer cryptfile.Close()
	cf := cryptfile.Global()
	for {
		id, size, err := readSaveSectionHeader(cf)
		if err != nil {
			return err
		}
		if id == 0 {
			break
		}
		if id != clientSaveInfoSectionID {
			if err := cf.Seek(size, io.SeekCurrent); err != nil {
				return err
			}
			continue
		}

		info := *clientSaveFileInfo()
		_, first := clientSaveSectionEntry(0)
		_, second := clientSaveSectionEntry(1)
		if first && second {
			if err := saveFileInfoSection(cf, &info); err != nil {
				return err
			}
		} else if err := cf.Seek(size, io.SeekCurrent); err != nil {
			return err
		}
		*record = *(*[packedClientSaveInfoSize]byte)(unsafe.Pointer(&info))
	}
	return copyClientSavePath(record[4:1028], path)
}

func loadClientSaveHeader(path string) error {
	if err := cryptfile.OpenGlobal(path, cryptfile.ReadOnly, crypt.SaveKey); err != nil {
		return err
	}
	defer cryptfile.Close()
	cf := cryptfile.Global()
	ClearQuickbarSlots_4602F0()

	for {
		id, size, err := readSaveSectionHeader(cf)
		if err != nil {
			return err
		}
		if id == 0 {
			break
		}
		found := false
		for index := range clientSaveSectionCount {
			section, present := clientSaveSectionEntry(index)
			if !present {
				break
			}
			if id == section {
				if err := transferClientSaveSection(cf, index); err != nil {
					return err
				}
				found = true
				break
			}
		}
		if !found {
			if err := cf.Seek(size, io.SeekCurrent); err != nil {
				return err
			}
		}
	}
	return copyClientSavePath(clientSaveFileInfo().PathBuf[:], path)
}

func writeClientSaveHeader(input unsafe.Pointer, all bool) error {
	info := clientSaveFileInfo()
	*(*[packedClientSaveInfoSize]byte)(unsafe.Pointer(info)) = *(*[packedClientSaveInfoSize]byte)(input)
	if err := cryptfile.OpenGlobal(info.Path(), cryptfile.WriteOnly, crypt.SaveKey); err != nil {
		return err
	}
	defer cryptfile.Close()
	cf := cryptfile.Global()
	for index := range clientSaveSectionCount {
		id, present := clientSaveSectionEntry(index)
		if !present {
			break
		}
		if !all && id != clientSaveInfoSectionID {
			continue
		}
		if err := cf.WriteU32(id); err != nil {
			return err
		}
		cf.SectionStart()
		err := transferClientSaveSection(cf, index)
		cf.SectionEnd()
		if err != nil {
			return err
		}
	}
	return cf.WriteU32(0)
}

func ReadPlayerSavePreview_41A000(path string, info *server.SaveGameInfo) int {
	return bool2int(readPlayerSavePreview(path, unsafe.Pointer(info)) == nil)
}

func LoadClientPlayerSave_41A480(path string) int {
	return bool2int(loadClientSaveHeader(path) == nil)
}

func WriteClientPlayerSave_41CEE0(info unsafe.Pointer, includeAllSections int) {
	writeClientSaveHeader(info, includeAllSections != 0)
}
