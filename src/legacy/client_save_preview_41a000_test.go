package legacy

import (
	"encoding/binary"
	"path/filepath"
	"testing"

	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestReadPlayerSavePreview_41A000(t *testing.T) {
	InitBlobData()
	path := filepath.Join(t.TempDir(), "preview.plr")
	output := server.SaveGameInfo{Flags: 0x11223344, Stage: 9}
	copy(clientSaveInfoPadding(&output), []byte{0xa1, 0x72})
	copy(output.PathBuf[:], "prior-path")
	if ReadPlayerSavePreview_41A000(path, &output) != 0 {
		t.Fatal("missing file reported as readable")
	}
	defaultFirstByte := memmap.Uint8(0x5D4594, savePreviewFileNameDefaultOffset_655304)
	if output.Flags != 0x11223344 || output.Stage != 9 || output.Path() != "prior-path" || output.FileNameBuf[0] != defaultFirstByte {
		t.Fatal("open failure changed the prior preview beyond its first filename byte")
	}

	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.SaveKey)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	writeSection := func(id uint32, payload []byte) {
		t.Helper()
		if err := cf.WriteU32(id); err != nil {
			t.Fatal(err)
		}
		cf.SectionStart()
		if _, err := cf.Write(payload); err != nil {
			t.Fatal(err)
		}
		cf.SectionEnd()
	}
	writePreview := func(flags uint32, stage byte) {
		data := binary.LittleEndian.AppendUint16(nil, 12)
		data = binary.LittleEndian.AppendUint32(data, flags)
		data = append(data, 0, 0, 1, 'W')           // Empty stored path and one-byte filename.
		data = append(data, make([]byte, 16+20)...) // Timestamp and appearance.
		data = append(data, 1, 'N', 0, 0, 1, 3, 6)  // Name, class, sex, level, map length.
		data = append(data, "war01a"...)
		writeSection(clientSaveInfoSectionID, append(data, stage))
	}
	writePreview(1, 2)
	writeSection(99, []byte{1, 2, 3, 4, 5})
	writePreview(0x12345604, 5)
	if err := cf.WriteU32(0); err != nil {
		t.Fatal(err)
	}
	if err := cf.Close(); err != nil {
		t.Fatal(err)
	}

	if ReadPlayerSavePreview_41A000(path, &output) == 0 {
		t.Fatal("could not read the encrypted preview")
	}
	if output.Flags != 0x12345604 || output.Stage != 5 || output.PlayerLevel != 3 || output.Player.Name() != "N" ||
		string(output.FileNameBuf[:2]) != "W\x00" || string(output.MapNameBuf[:7]) != "war01a\x00" || output.Path() != path {
		t.Fatalf("unexpected preview flags=%#x stage=%d level=%d name=%q map=%q path=%q", output.Flags, output.Stage, output.PlayerLevel, output.Player.Name(), output.MapNameBuf[:7], output.Path())
	}
	if got := clientSaveInfoPadding(&output); got[0] != 0xa1 || got[1] != 0x72 {
		t.Fatalf("preview changed padding after the PE32 record: %x", got)
	}
}

func TestSavePreviewMissingRegistrationSkipsOnlyPayload(t *testing.T) {
	initCharacterSaveScanHeaders(t)
	path := filepath.Join(t.TempDir(), "preview.plr")
	writePlayerScanHeader(t, path, 4)
	record := clientSaveFileInfo()
	old := *record
	t.Cleanup(func() { *record = old })
	record.Flags = 2
	for _, row := range []uintptr{0, 1} {
		present := memmap.PtrUint32(0x587000, clientSaveSectionTableOffset_594A80+row*clientSaveSectionDescriptorSize)
		*present = 0
		var output server.SaveGameInfo
		if ReadPlayerSavePreview_41A000(path, &output) != 1 || output.Flags != 2 || output.Path() != path {
			t.Fatalf("missing row %d: flags=%d path=%q", row, output.Flags, output.Path())
		}
		*present = 1
		if ReadPlayerSavePreview_41A000(path, &output) != 1 || output.Flags != 4 || record.Flags != 2 {
			t.Fatalf("restored row %d: flags=%d global=%d", row, output.Flags, record.Flags)
		}
	}
}
