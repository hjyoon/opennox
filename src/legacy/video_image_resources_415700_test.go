package legacy

import (
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func imageResourceTestFile(t *testing.T, data []byte) *binfile.MemFile {
	t.Helper()
	owned, _ := alloc.CloneSlice(data)
	file := binfile.NewMemFile(unsafe.Pointer(&owned[0]), len(owned))
	t.Cleanup(file.Free)
	return file
}

func appendTestImageName(data []byte, text string) []byte {
	return append(append(data, byte(len(text))), text...)
}

func TestImageResources_415700UsesNativeRowsAndPlayback(t *testing.T) {
	data := binary.LittleEndian.AppendUint32(nil, 6)
	for index := range 2 {
		data = append(appendTestImageName(data, "shared"), ImageRefStatic)
		data = binary.LittleEndian.AppendUint32(data, uint32(index))
	}
	data = append(appendTestImageName(data, ""), ImageRefStatic)
	data = binary.LittleEndian.AppendUint32(data, 2)
	data = append(appendTestImageName(data, "turn"), ImageRefAnimated, 3, 2)
	data = appendTestImageName(data, "OneShot\x00note")
	data = binary.LittleEndian.AppendUint32(data, 3)
	data = binary.LittleEndian.AppendUint32(data, 0xffffffff)
	data = appendTestImageName(append(data, 3), "missing.pcx")
	data = binary.LittleEndian.AppendUint32(data, 4)
	data = append(appendTestImageName(data, "empty"), ImageRefAnimated, 0, 0)
	data = appendTestImageName(data, "Loop")
	data = append(appendTestImageName(data, "empty turn"), ImageRefAnimated, 0, 0)
	data = appendTestImageName(data, "OneShot")
	data = append(data, "next"...)

	var frameTokens [2]byte
	first := noxrender.ImageHandle(unsafe.Pointer(&frameTokens[0]))
	last := noxrender.ImageHandle(unsafe.Pointer(&frameTokens[1]))
	file := imageResourceTestFile(t, data)
	table, err := ReadImageResources_415700(file, func(index int, kind byte, name string) noxrender.ImageHandle {
		switch {
		case index == 3:
			return first
		case index == 4:
			return last
		case index == -1 && kind == 3 && name == "missing.pcx":
			return nil
		default:
			t.Fatalf("unexpected image reference (%d, %d, %q)", index, kind, name)
			return nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer table.Free_42F526()
	if len(table) != 6 || string(file.Data()) != "next" {
		t.Fatalf("loaded %d image rows, remainder %q", len(table), file.Data())
	}
	if ref := table.Find_42FA20("shared"); ref != &table[0] || ref.ImageIndex() != 0 {
		t.Fatal("lookup did not select the first resource with this name")
	}
	if ref := table.Find_42FA20(""); ref != &table[2] || ref.ImageIndex() != 2 {
		t.Fatal("empty name did not select its resource")
	}
	if table.Find_42FA20("SHARED") != nil || table[2].Animation() != nil {
		t.Fatal("incorrect resource name comparison or kind")
	}
	turn := table.Find_42FA20("turn")
	animation := turn.Animation()
	animation.StartInputTick = 0xfffffffb
	animation.OnEnd = unsafe.Pointer(&frameTokens[0])
	endCalls := 0
	onEnd := func(ref *ImageRef) {
		if ref != turn {
			t.Fatal("callback received a different image reference")
		}
		endCalls++
	}
	if got := turn.FrameAtInputTick_4BE640(0xfffffffb, onEnd); got != first || endCalls != 0 {
		t.Fatal("first frame timing differs")
	}
	if got := turn.FrameAtInputTick_4BE640(0xfffffffe, onEnd); got != nil || endCalls != 0 {
		t.Fatal("missing external frame differs")
	}
	if got := turn.FrameAtInputTick_4BE640(3, onEnd); got != last || endCalls != 1 {
		t.Fatal("last frame and callback differ after input tick overflow")
	}
	empty := table.Find_42FA20("empty")
	if empty.Animation().FrameCount != 0 || empty.FrameAtInputTick_4BE640(15, onEnd) != nil || endCalls != 1 {
		t.Fatal("empty animation selected a frame or completed")
	}
	emptyTurn := table.Find_42FA20("empty turn")
	emptyTurn.Animation().OnEnd = unsafe.Pointer(&frameTokens[0])
	if got := emptyTurn.FrameAtInputTick_4BE640(15, func(ref *ImageRef) {
		if ref != emptyTurn {
			t.Fatal("empty one-shot callback received a different reference")
		}
		endCalls++
	}); got != nil || endCalls != 2 {
		t.Fatal("empty one-shot animation did not complete cleanly")
	}
	if animation.Frame(-1) != nil || animation.Frame(3) != nil {
		t.Fatal("invalid explicit frame index selected a frame")
	}
}

func TestImageResources_415700DropsTruncatedFrameArray(t *testing.T) {
	data := binary.LittleEndian.AppendUint32(nil, 2)
	data = append(appendTestImageName(data, "loaded"), ImageRefAnimated, 1, 0)
	data = appendTestImageName(data, "Loop")
	data = binary.LittleEndian.AppendUint32(data, 12)
	data = append(appendTestImageName(data, "truncated"), ImageRefAnimated, 2, 0)
	data = appendTestImageName(data, "Loop")
	data = binary.LittleEndian.AppendUint32(data, 13)
	file := imageResourceTestFile(t, data)
	table, err := ReadImageResources_415700(file, func(int, byte, string) noxrender.ImageHandle { return nil })
	if table != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated frame array returned %d resources, error %v", len(table), err)
	}
}
