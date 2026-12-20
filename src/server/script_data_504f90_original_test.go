package server

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

type scriptDataOriginalCase struct {
	Name, Mode string
	Sizes      []int
	Wire       []byte
	Globals    []uint32
	Timers     [][6]uint32
	LastID     uint32
}

type originalTimerWriter struct {
	sizes []int
	wire  []byte
	after func(item int)
}

func (w *originalTimerWriter) WriteU16(value uint16) error {
	w.wire = binary.LittleEndian.AppendUint16(w.wire, value)
	w.transferred(2)
	return nil
}

func (w *originalTimerWriter) WriteU32(value uint32) error {
	w.wire = binary.LittleEndian.AppendUint32(w.wire, value)
	w.transferred(4)
	return nil
}

func (w *originalTimerWriter) transferred(size int) {
	w.sizes = append(w.sizes, size)
	if w.after != nil {
		w.after(len(w.sizes))
	}
}

func (row scriptDataOriginalCase) writeServer() *Server {
	s := new(Server)
	s.SetFrame(70)
	s.NoxScriptVM.vm.funcs = []ScriptFunc{{}, {Values: []uint32{0x12345678, 0x89abcdef, 7}}}
	switch row.Name {
	case "empty-queue":
		return s
	case "global-descriptor-empty":
		s.NoxScriptVM.vm.funcs[globalScriptVariableDescriptor].Values = nil
		return s
	case "no-function-table":
		s.NoxScriptVM.vm.funcs = nil
	}
	trigger := &Object{ScriptIDVal: 307}
	caller := &Object{ScriptIDVal: 701}
	s.NewTimer(24, 11, 35)
	first := s.Activators.firstTimer_833958
	first.args.Trigger, first.args.Caller = trigger, caller
	if row.Name != "live-during-write" {
		s.NewTimer(47, 12, 0)
		first.nextTimer.args.Caller = caller
	}
	return s
}

func (row scriptDataOriginalCase) writeTimers(t *testing.T) {
	t.Helper()
	s := row.writeServer()
	var writer originalTimerWriter
	if row.Name == "live-during-write" {
		timer := s.Activators.firstTimer_833958
		writer.after = func(item int) {
			switch item {
			case 1:
				s.SetFrame(106)
			case 4:
				timer.args.Callback = 19
			case 5:
				timer.args.Arg = 77
			case 6:
				timer.args.Trigger = &Object{ScriptIDVal: 501}
			case 7:
				timer.args.Caller = &Object{ScriptIDVal: 901}
			}
		}
	}
	if err := s.Activators.writeTimers_51AEA0(s.Frame, &writer); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(writer.sizes, row.Sizes) || !bytes.Equal(writer.wire, row.Wire) {
		t.Fatalf("timer transfers = %v %x; want %v %x", writer.sizes, writer.wire, row.Sizes, row.Wire)
	}
}

func (row scriptDataOriginalCase) writeMap(t *testing.T) {
	t.Helper()
	oldFlags := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(oldFlags)
	})
	noxflags.UnsetGame(oldFlags)
	if row.Name != "non-host-script-data" {
		noxflags.SetGame(noxflags.GameHost)
	}
	if row.Name == "generating-map-script-data" {
		noxflags.SetGame(noxflags.GameMapGeneration)
	}

	path := filepath.Join(t.TempDir(), "script-data.dat")
	file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	s := row.writeServer()
	transferErr := s.ReadWriteMapScriptData_504F90(file)
	if err := errors.Join(transferErr, file.Close()); err != nil {
		t.Fatal(err)
	}
	if wire, err := os.ReadFile(path); err != nil || !bytes.Equal(wire, row.Wire) {
		t.Fatalf("ScriptData payload = %x, %v; want %x", wire, err, row.Wire)
	}
}

func (row scriptDataOriginalCase) readMapAndTimers(t *testing.T) {
	t.Helper()
	s := new(Server)
	s.SetFrame(1000)
	s.NoxScriptVM.vm.funcs = []ScriptFunc{{}, {Values: []uint32{0x12345678, 0x89abcdef, 7}}}
	s.NewTimer(5, 13, 77)
	s.Activators.lastTimerID_5C4BC4 = 31999

	wire := row.Wire
	if row.Name == "live-clock" {
		// Start at the timer section to supply a distinct frame for each record.
		wire = wire[row.Sizes[0]+row.Sizes[1]+row.Sizes[2]:]
	}
	file := openPlainScriptDataForTest(t, wire)
	if row.Name == "live-clock" {
		var frame uint32 = 1000
		if err := s.Activators.readTimers_51AF80(func() uint32 {
			current := frame
			frame += 10
			return current
		}, file); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := s.ReadWriteMapScriptData_504F90(file); err != nil {
			t.Fatal(err)
		}
		if globals := s.NoxScriptVM.Funcs()[globalScriptVariableDescriptor].Values; !slices.Equal(globals, row.Globals) {
			t.Fatalf("globals = %v, want %v", globals, row.Globals)
		}
	}
	if _, err := file.ReadU8(); !errors.Is(err, io.EOF) {
		t.Fatalf("expected end of ScriptData, got %v", err)
	}
	var timers [][6]uint32
	var previous *scriptTimer
	for timer := s.Activators.firstTimer_833958; timer != nil; timer = timer.nextTimer {
		if timer.previousTimer != previous || len(timers) >= len(row.Timers) {
			t.Fatal("restored timer links or count differ from the original")
		}
		timers = append(timers, [6]uint32{
			timer.deadlineFrame, uint32(timer.args.Callback), timer.args.Arg, timer.timerID, timer.savedTriggerScriptID, timer.savedCallerScriptID,
		})
		previous = timer
	}
	if !slices.Equal(timers, row.Timers) || s.Activators.lastTimerID_5C4BC4 != row.LastID {
		t.Fatalf("restored timers/last ID = %v/%d, want %v/%d", timers, s.Activators.lastTimerID_5C4BC4, row.Timers, row.LastID)
	}
}

func TestOriginalScriptDataTransfers504F90(t *testing.T) {
	data, err := os.ReadFile("testdata/script_data_transfers_504f90_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []scriptDataOriginalCase
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 12 {
		t.Fatalf("original comparison contains %d rows, want 12", len(rows))
	}
	for _, row := range rows {
		t.Run(row.Name, func(t *testing.T) {
			switch row.Mode {
			case "timer":
				row.writeTimers(t)
			case "map":
				row.writeMap(t)
			case "read":
				row.readMapAndTimers(t)
			default:
				t.Fatalf("unknown ScriptData mode %q", row.Mode)
			}
		})
	}
}
