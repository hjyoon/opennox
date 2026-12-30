package legacy

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestSaveFileInfoFieldOrder41C3B0(t *testing.T) {
	oldFlags := noxflags.GetGame()
	oldPlayer, oldWord := LocalClientPlayer_853BB0(), worldOwnerStorage.localClientPlayerWord_853BB0
	mapName := memmap.PtrT[[32]byte](0x85B3FC, currentMapNameOffset_85B420)
	oldMap := *mapName
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		SetLocalClientPlayer_853BB0(oldPlayer)
		worldOwnerStorage.localClientPlayerWord_853BB0 = oldWord
		*mapName = oldMap
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeQuest)
	SetLocalClientPlayer_853BB0(&server.Player{Level: 203})
	*mapName = [32]byte{}
	copy(mapName[:], "current-map")

	info := server.SaveGameInfo{
		Flags: 0x80000403,
		Player: server.SavePlayerInfo{
			SkinColor:      types.RGB{R: 10, G: 11, B: 12},
			HairColor:      types.RGB{R: 13, G: 14, B: 15},
			MustacheColor:  types.RGB{R: 16, G: 17, B: 18},
			GoateeColor:    types.RGB{R: 19, G: 20, B: 21},
			BeardColor:     types.RGB{R: 22, G: 23, B: 24},
			PantsColor:     25,
			Shirt1Color:    26,
			Shirt2Color:    27,
			Shoes1Color:    28,
			Shoes2Color:    29,
			NameBuf:        [25]uint16{0x0041, 0xD559, 0xD83D, 0xDE42},
			PlayerClassVal: 2,
			IsFemaleVal:    19,
		},
		Stage: 37,
	}
	copy(info.PathBuf[:], "sample.plr")
	copy(info.FileNameBuf[:], "sample")

	path := filepath.Join(t.TempDir(), "file-info.bin")
	writer, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if err := saveFileInfoSection(writer, &info); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	// Field offsets and transfer order from GAME.EXE 0041C3B0.
	want := binary.LittleEndian.AppendUint16(nil, 12)
	want = binary.LittleEndian.AppendUint32(want, 0x80000406)
	want = append(want, "\x0a\x00sample.plr\x06sample"...)
	ts := info.Timestamp
	for _, field := range [...]uint16{ts.Year, ts.Month, ts.DayOfWeek, ts.Day, ts.Hour, ts.Minute, ts.Second, ts.Milliseconds} {
		want = binary.LittleEndian.AppendUint16(want, field)
	}
	want = append(want, 13, 14, 15, 10, 11, 12, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29)
	want = append(want, 4, 0x41, 0, 0x59, 0xd5, 0x3d, 0xd8, 0x42, 0xde)
	want = append(want, 2, 0, 203, byte(len("current-map")))
	want = append(want, "current-map"...)
	want = append(want, 37)
	if !bytes.Equal(got, want) {
		t.Fatalf("file info bytes\n got %x\nwant %x", got, want)
	}

	reader, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var loaded server.SaveGameInfo
	if err := saveFileInfoSection(reader, &loaded); err != nil {
		t.Fatal(err)
	}
	if loaded != info {
		t.Fatal("loading the file info did not restore the written fields")
	}
}

func TestSaveFileInfoPreservesPartialNameRead41C670(t *testing.T) {
	path := filepath.Join(t.TempDir(), "partial-file-info.bin")
	// Empty path and filename, then zeroed time and appearance. The name
	// ends partway through its second UTF-16 code unit.
	data := binary.LittleEndian.AppendUint16(nil, 12)
	data = append(data, make([]byte, 4+2+1+16+20)...)
	data = append(data, 3, 0x34, 0x12, 0x78)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info := server.SaveGameInfo{Player: server.SavePlayerInfo{NameBuf: [25]uint16{0x1111, 0xabcd, 0xffff, 0x4567}}}
	if err := saveFileInfoSection(file, &info); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("short name read error = %v, want unexpected EOF", err)
	}
	want := [25]uint16{0x1234, 0xab78, 0xffff, 0x4567}
	if info.Player.NameBuf != want {
		t.Fatalf("partially read name = %04x, want %04x", info.Player.NameBuf[:4], want[:4])
	}
}
