package legacy

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestWriteClientPlayerSaveSections41CEE0(t *testing.T) {
	failedTransfer := errors.New("test transfer failed")
	for _, tc := range []struct {
		name       string
		all        bool
		failID     uint32
		missingRow int
		cannotOpen bool
		wantIDs    []uint32
	}{
		{name: "preview only", missingRow: -1, wantIDs: []uint32{1}},
		{name: "all sections", all: true, missingRow: -1, wantIDs: []uint32{7, 1, 12}},
		{name: "stop at empty registration", all: true, missingRow: 1, wantIDs: []uint32{7}},
		{name: "finalize failed section", all: true, failID: 1, missingRow: -1, wantIDs: []uint32{7, 1}},
		{name: "copy before open failure", all: true, missingRow: -1, cannotOpen: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registrations := memmap.PtrT[[len(clientSaveSections)][3]uint32](0x587000, clientSaveSectionTableOffset_594A80)
			oldRegistrations, oldSections := *registrations, clientSaveSections
			record := clientSaveFileInfo()
			oldRecord := *record
			padding := clientSaveInfoPadding(record)
			oldPadding := bytes.Clone(padding)
			t.Cleanup(func() {
				record.CopyPE32FieldsFrom(&oldRecord)
				copy(padding, oldPadding)
				*registrations, clientSaveSections = oldRegistrations, oldSections
			})

			var transferred []uint32
			for i, section := range clientSaveSections {
				registrations[i][0] = 1
				registrations[i][1] = section.id
				clientSaveSections[i].transfer = func(file *cryptfile.CryptFile) error {
					transferred = append(transferred, section.id)
					if err := file.WriteU32(0x33110000 | section.id); err != nil {
						return err
					}
					if section.id == tc.failID {
						return failedTransfer
					}
					return nil
				}
			}
			if tc.missingRow >= 0 {
				registrations[tc.missingRow][0] = 0
			}
			dir := t.TempDir()
			if tc.cannotOpen {
				dir = filepath.Join(dir, "regular-file")
				if err := os.WriteFile(dir, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(dir, "test.plr")
			source := server.SaveGameInfo{Flags: 0x11223344, PlayerLevel: 9, Stage: 17}
			copy(source.PathBuf[:], path)
			source.Player.SetName("Test")
			copy(clientSaveInfoPadding(&source), []byte{0xc6, 0x19})
			copy(padding, []byte{0xd4, 0x63})
			err := WriteClientPlayerSave_41CEE0(&source, tc.all)
			switch {
			case tc.cannotOpen:
				if err == nil {
					t.Error("opening a save under a regular file reported success")
				}
			case tc.failID != 0:
				if !errors.Is(err, failedTransfer) {
					t.Errorf("failed section error = %v, want %v", err, failedTransfer)
				}
			case err != nil:
				t.Fatal(err)
			}
			if !slices.Equal(transferred, tc.wantIDs) {
				t.Errorf("transferred sections = %v, want %v", transferred, tc.wantIDs)
			}
			if *record != source || !bytes.Equal(padding, []byte{0xd4, 0x63}) {
				t.Error("writer did not copy the PE32 fields and preserve the adjacent padding")
			}
			if cryptfile.Global() != nil {
				t.Error("writer left the global stream open")
			}
			if tc.cannotOpen {
				return
			}

			file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.SaveKey)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			for _, want := range tc.wantIDs {
				id, readErr := file.ReadU32()
				size, sizeErr := file.ReadAlignedU32()
				content, dataErr := file.ReadU32()
				if id != want || size != 4 || content != 0x33110000|want || readErr != nil || sizeErr != nil || dataErr != nil {
					t.Fatalf("section %d = id %d, size %d, data %#x, errors %v/%v/%v", want, id, size, content, readErr, sizeErr, dataErr)
				}
			}
			if tc.failID == 0 {
				if terminator, err := file.ReadU32(); terminator != 0 || err != nil {
					t.Fatalf("terminator = %d, %v", terminator, err)
				}
			}
		})
	}
}

func clientSaveInfoPadding(info *server.SaveGameInfo) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(info)), int(unsafe.Sizeof(*info)))[server.SaveGameInfoPE32Size:]
}
