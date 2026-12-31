package legacy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

type compactFloorTransferEvent struct {
	Width int
	Value uint32
	Layer [4]uint32
}

type compactFloorTestStream struct {
	read   bool
	input  []uint32
	layer  *floorTileFields
	failAt int
	events []compactFloorTransferEvent
}

func (stream *compactFloorTestStream) ReadOnly() bool { return stream.read }

func (stream *compactFloorTestStream) ReadWrite([]byte) (int, error) {
	return 0, errors.New("unexpected dense transfer in compact floor fixture")
}

func (stream *compactFloorTestStream) ReadWriteU8(value byte) (byte, error) {
	data, err := stream.transfer(1, uint32(value))
	return byte(data), err
}

func (stream *compactFloorTestStream) ReadWriteU16(value uint16) (uint16, error) {
	data, err := stream.transfer(2, uint32(value))
	return uint16(data), err
}

func (stream *compactFloorTestStream) transfer(width int, value uint32) (uint32, error) {
	index := len(stream.events)
	stream.events = append(stream.events, compactFloorTransferEvent{Width: width, Value: value, Layer: compactFloorFieldWords(*stream.layer)})
	if index == stream.failAt || stream.read && index >= len(stream.input) {
		return 0, io.ErrUnexpectedEOF
	}
	if stream.read {
		return stream.input[index], nil
	}
	return value, nil
}

func compactFloorFieldWords(fields floorTileFields) [4]uint32 {
	return [4]uint32{uint32(fields.TileIndex), uint32(fields.TileVariant), uint32(fields.EdgeIndex), uint32(fields.EdgeVariant)}
}

func compactFloorFieldsFromWords(words [4]uint32) floorTileFields {
	return floorTileFields{TileIndex: int32(words[0]), TileVariant: int32(words[1]), EdgeIndex: int32(words[2]), EdgeVariant: int32(words[3])}
}

func useCompactFloorSubtilePool(t *testing.T) *[2]tileListNativeNode411350 {
	t.Helper()
	previous := floorEditorState.freeSubtiles_663EC8.Head
	t.Cleanup(func() { floorEditorState.freeSubtiles_663EC8.Head = previous })
	pool := new([2]tileListNativeNode411350)
	pool[0].Next = &pool[1]
	floorEditorState.freeSubtiles_663EC8.Head = &pool[0]
	return pool
}

func TestMapgenCompactFloorLayerAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00422A40 with stream calls observed at 00426AC0.
	var samples []struct {
		Name        string
		Read        bool
		Initial     [4]uint32
		OldSubtiles [][4]uint32
		Input       []uint32
		Events      []compactFloorTransferEvent
		Output      [4]uint32
		Subtiles    [][4]uint32
	}
	data, err := os.ReadFile("testdata/mapgen_compact_floor_layer_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 4 {
		t.Fatalf("original capture has %d transfer cases, want 4", len(samples))
	}
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) {
			useCompactFloorSubtilePool(t)
			fields := compactFloorFieldsFromWords(sample.Initial)
			old := make([]tileListNativeNode411350, len(sample.OldSubtiles))
			var head *tileListNativeNode411350
			tail := &head
			for i, words := range sample.OldSubtiles {
				old[i].FloorTileFields = compactFloorFieldsFromWords(words)
				*tail = &old[i]
				tail = &old[i].Next
			}
			stream := compactFloorTestStream{read: sample.Read, layer: &fields, input: sample.Input, failAt: -1}
			if err := transferFloorLayer_422A40(&stream, &fields, &head, false, nil); err != nil {
				t.Fatal(err)
			}
			if len(stream.events) != len(sample.Events) {
				t.Fatalf("got %d transfers, want %d", len(stream.events), len(sample.Events))
			}
			for i, want := range sample.Events {
				got := stream.events[i]
				// A read ignores the initial bytes of the subtile scratch word.
				if sample.Read && i >= 5 {
					want.Value = got.Value
				}
				if got != want {
					t.Errorf("transfer %d = %+v, want %+v", i, got, want)
				}
			}
			if got := compactFloorFieldWords(fields); got != sample.Output {
				t.Errorf("layer fields = %08x, want %08x", got, sample.Output)
			}
			for i, want := range sample.Subtiles {
				if head == nil {
					t.Fatalf("missing subtile %d", i)
				}
				if got := compactFloorFieldWords(head.FloorTileFields); got != want {
					t.Errorf("subtile %d = %08x, want %08x", i, got, want)
				}
				head = head.Next
			}
			if head != nil {
				t.Error("unexpected additional subtile")
			}
		})
	}
}

func TestMapgenCompactFloorLayerReadFailurePreservesCompletedData(t *testing.T) {
	initial := floorTileFields{TileIndex: 0x3701, TileVariant: 0x13007, EdgeIndex: 0x402, EdgeVariant: 0x813}
	input := []uint32{1, 0xff01, 2, 3, 2, 7, 0xffff, 2, 6, 9, 0x8000, 3, 0x3b}
	complete := floorTileFields{TileIndex: 1, TileVariant: -255, EdgeIndex: 2, EdgeVariant: 3}
	first := floorTileFields{TileIndex: 7, TileVariant: -1, EdgeIndex: 2, EdgeVariant: 6}
	for failAt := range input {
		t.Run(fmt.Sprintf("transfer-%d", failAt), func(t *testing.T) {
			pool := useCompactFloorSubtilePool(t)
			fields, old := initial, tileListNativeNode411350{}
			head := &old
			stream := compactFloorTestStream{read: true, layer: &fields, input: input, failAt: failAt}
			err := transferFloorLayer_422A40(&stream, &fields, &head, false, nil)
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("read error = %v", err)
			}

			// Four layer fields, a count, then four fields per subtile.
			wantFields, wantHead, wantFree := complete, &old, &pool[0]
			switch {
			case failAt < 4:
				wantFields = initial
			case failAt == 4:
				// The old list stays attached until the count is read.
			case failAt < 9:
				wantHead = nil
			default:
				wantHead, wantFree = &pool[0], &pool[1]
				if pool[0].FloorTileFields != first || pool[0].Next != nil {
					t.Fatalf("completed subtile = %+v", pool[0])
				}
			}
			if fields != wantFields || head != wantHead || floorEditorState.freeSubtiles_663EC8.Head != wantFree ||
				wantFree.FloorTileFields != (floorTileFields{}) {
				t.Fatalf("after failed read, fields %+v, list %p, free node %p", fields, head, floorEditorState.freeSubtiles_663EC8.Head)
			}
		})
	}
}
