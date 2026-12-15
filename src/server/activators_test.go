package server

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func TestNewServerUsesOriginalScriptTimerCounter(t *testing.T) {
	s := New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	if id := s.NewTimer(1, 1, 0); id != 2 {
		t.Errorf("first timer ID = %d, want 2", id)
	}
	s.Activators.CancelAll()
	if id := s.NewTimer(1, 2, 0); id != 3 {
		t.Errorf("first timer ID after reset = %d, want 3", id)
	}
}

func TestTimerCallbackCanCancelTheNextTimer(t *testing.T) {
	s := new(Server)
	s.NewTimer(0, 1, 0)
	cancelledID := s.NewTimer(0, 2, 0)
	s.NewTimer(0, 3, 0)
	var fired []int
	s.Activators.EachTriggered(0, func(args ActivatorArgs) {
		fired = append(fired, args.Callback)
		if args.Callback == 1 {
			if !s.Activators.Cancel(cancelledID) {
				t.Fatal("expected to cancel the next queued timer")
			}
			s.NewTimer(0, 4, 0)
		}
	})
	if want := []int{1, 3, 4}; !slices.Equal(fired, want) {
		t.Errorf("fired timers = %v, want %v", fired, want)
	}
}

func TestScriptTimersReadTheLiveFrameAfterACallback(t *testing.T) {
	s := new(Server)
	s.NoxScriptVM.Init(s)
	s.SetFrame(90)
	var fired []string
	firstCallback := s.NoxScriptVM.AsFuncIndex("advance timer frame", func() {
		fired = append(fired, "first")
		s.SetFrame(100)
	})
	secondCallback := s.NoxScriptVM.AsFuncIndex("next timer at live frame", func() {
		fired = append(fired, "second")
	})
	s.NewTimer(0, firstCallback, 0)
	s.NewTimer(10, secondCallback, 0)
	s.NoxScriptVM.ActRun()
	if want := []string{"first", "second"}; !slices.Equal(fired, want) {
		t.Errorf("timer callbacks = %v, want %v", fired, want)
	}
}

func TestLoadActivatorsRejectsATruncatedRecordBeforeScheduling(t *testing.T) {
	// Two records are announced, but only the first record is complete.
	payload := binary.LittleEndian.AppendUint16(nil, 1)
	for _, word := range []uint32{100, 2, 110, 11, 7, 0, 0, 115} {
		payload = binary.LittleEndian.AppendUint32(payload, word)
	}
	payload = binary.LittleEndian.AppendUint16(payload, 0xbeef)
	path := filepath.Join(t.TempDir(), "timers.dat")
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	s := new(Server)
	s.SetFrame(200)
	s.NewTimer(0, 42, 0)
	if err := s.LoadActivators(file); err == nil {
		t.Error("timer loader accepted a truncated record")
	}
	var fired []int
	s.Activators.EachTriggered(250, func(args ActivatorArgs) {
		fired = append(fired, args.Callback)
	})
	if want := []int{42}; !slices.Equal(fired, want) {
		t.Errorf("timers after failed load = %v, want %v", fired, want)
	}
	if id := s.NewTimer(0, 43, 0); id != 2 {
		t.Errorf("next timer ID after failed load = %d, want 2", id)
	}
}

func TestLoadActivatorsReadsTheFrameForEachRestoredTimer_51B02D(t *testing.T) {
	payload := binary.LittleEndian.AppendUint16(nil, 1)
	for _, word := range []uint32{100, 2, 140, 1, 0, 0, 0, 160, 2, 0, 0, 0} {
		payload = binary.LittleEndian.AppendUint32(payload, word)
	}
	file := openPlainScriptDataForTest(t, payload)
	var queue serverActivators
	frames := []uint32{1000, 1010}
	if err := queue.readTimers_51AF80(func() uint32 {
		if len(frames) == 0 {
			t.Fatal("timer restore read the frame more than once per record")
		}
		frame := frames[0]
		frames = frames[1:]
		return frame
	}, file); err != nil {
		t.Fatal(err)
	}
	var deadlines []uint32
	for timer := queue.firstTimer_833958; timer != nil; timer = timer.nextTimer {
		deadlines = append(deadlines, timer.deadlineFrame)
	}
	if want := []uint32{1040, 1070}; len(frames) != 0 || !slices.Equal(deadlines, want) {
		t.Fatalf("restored deadlines = %v with %d unread clock values, want %v", deadlines, len(frames), want)
	}
}

func TestMapScriptDataRollsBackGlobalsOnTruncatedTimers_50502F(t *testing.T) {
	payload := binary.LittleEndian.AppendUint16(nil, 1)
	payload = append(payload, 1)
	payload = binary.LittleEndian.AppendUint32(payload, 99)
	payload = binary.LittleEndian.AppendUint16(payload, 1)
	// The first timer is complete. The second record is missing its caller.
	for _, word := range []uint32{100, 2, 140, 1, 0, 0, 0, 160, 2, 0, 0} {
		payload = binary.LittleEndian.AppendUint32(payload, word)
	}
	file := openPlainScriptDataForTest(t, payload)
	s := new(Server)
	s.SetFrame(1000)
	s.NoxScriptVM.vm.funcs = []ScriptFunc{{}, {Values: []uint32{77}}}
	s.NewTimer(5, 3, 0)
	first := s.Activators.firstTimer_833958
	if err := s.readMapScriptData_504F90(file); err == nil {
		t.Fatal("loaded ScriptData with an incomplete timer record")
	}
	if got := s.NoxScriptVM.vm.funcs[1].Values[0]; got != 77 {
		t.Fatalf("global word after failed restore = %d, want 77", got)
	}
	if s.Activators.firstTimer_833958 != first || first.nextTimer != nil || s.Activators.lastTimerID_5C4BC4 != first.timerID {
		t.Fatal("failed restore changed the live timer list or its counter")
	}
}

func openPlainScriptDataForTest(t *testing.T, payload []byte) *cryptfile.CryptFile {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script-data.dat")
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	return file
}

func TestMapScriptDataChecksumsGlobalsAsOneItem(t *testing.T) {
	oldFlags := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(oldFlags)
	})
	noxflags.UnsetGame(oldFlags)
	noxflags.SetGame(noxflags.GameHost)

	s := new(Server)
	s.SetFrame(77)
	s.NoxScriptVM.vm.funcs = []ScriptFunc{{}, {Values: []uint32{0x12345678, 0x89abcdef, 0}}}
	s.NewTimer(10, 11, 35)
	path := filepath.Join(t.TempDir(), "script-data.map")
	output, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	checksumOffset, err := output.ReserveChecksumBlock_4268E0()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Nox_server_mapRWScriptData_504F90(output, nil); err != nil {
		t.Fatal(err)
	}
	if err := output.WriteChecksum_4268F0(checksumOffset); err != nil {
		t.Fatal(err)
	}
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}

	input, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	checksum, err := input.ReadAlignedU32()
	if err != nil {
		t.Fatal(err)
	}
	// Executing GAME.EXE 00504F90 and 00426BD0 with this state yields this checksum.
	if want := uint32(0x9967d0a6); checksum != want {
		t.Errorf("ScriptData checksum = %08X, want %08X", checksum, want)
	}
}
