package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptMechanismsPublishDoorAudioDirectly(t *testing.T) {
	flags := noxflags.GetGame()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(flags)
	})
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	world.noxScript.Init(world)
	world.Audio.Init(world.Server)
	t.Cleanup(world.Audio.Free)
	for _, id := range []sound.ID{sound.SoundLock, sound.SoundUnlock} {
		name := id.String()
		data := append(append([]byte{byte(len(name))}, name...), 7, 1, 's', 0, 0)
		buffer, _ := alloc.CloneSlice(data)
		file := binfile.NewMemFile(unsafe.Pointer(&buffer[0]), len(buffer))
		readOK := world.Audio.ReadAVNT(file)
		file.Free()
		if !readOK || world.Audio.SampleReferenceCount_501940(id) != 1 {
			t.Fatalf("initialize sample for %s", name)
		}
	}
	if !world.Objs.InitHigh(1) {
		t.Fatal("initialize object pool")
	}
	door := world.Objs.NewObject(&server.ObjectType{})
	if door == nil {
		t.Fatal("allocate door")
	}
	update, release := alloc.NewHigh(server.DoorUpdateData{})
	t.Cleanup(release)
	update.LockCode = 5
	door.ScriptIDVal, door.ObjClass, door.UpdateData = 21, object.ClassDoor, unsafe.Pointer(update)
	world.Objs.List = door
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	var wantedID sound.ID
	var wantedLock uint8
	var calls int
	world.Audio.OnSound(func(id sound.ID, kind int, source *server.Object, _ types.Pointf) {
		if id != wantedID || kind != 0 || source != door || update.LockCode != wantedLock {
			t.Fatal("door state or sound differs at the hearing callback")
		}
		world.Audio.EachEvent(func(*server.AudioEvent) {
			t.Fatal("audio reached the event queue before the hearing callback")
		})
		calls++
	})

	for _, c := range []struct {
		slot asm.Builtin
		id   sound.ID
		code uint8
	}{{asm.BuiltinLockDoor, sound.SoundLock, 5}, {asm.BuiltinUnlockDoor, sound.SoundUnlock, 0}} {
		wantedID, wantedLock, calls = c.id, c.code, 0
		runClassicMapTargetBuiltin(t, world, "ChangeDoorLock", "", c.slot, 0, 21)
		if calls != 1 || update.LockCode != c.code {
			t.Fatalf("builtin %d left lock code %d and %d hearing calls", c.slot, update.LockCode, calls)
		}
		queued := 0
		world.Audio.EachEvent(func(event *server.AudioEvent) {
			if event.Sound != c.id || event.Obj != door || event.Kind != 0 || event.Code != 0 {
				t.Fatalf("unexpected door sound %+v", event)
			}
			queued++
		})
		if queued != 1 {
			t.Fatalf("builtin %d queued %d sounds, want 1", c.slot, queued)
		}
		world.Audio.Reset()
	}
}

func TestClassicScriptMechanismsElevatorStateIsAnUnsignedByte(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	elevator := &server.Object{
		ScriptIDVal: 21,
		ObjClass:    object.ClassElevator,
		UpdateData:  unsafe.Pointer(&server.ElevatorUpdateData{MovementState: 0xff}),
	}
	world.Objs.List = elevator
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	if got := runClassicMapTargetBuiltin(t, world, "ElevatorState", "", asm.BuiltinGetElevatorStatus, 1, 21); got != 255 {
		t.Fatalf("GetElevatorStatus = %d, want 255", got)
	}
	elevator.ObjClass = object.ClassElevatorShaft
	if got := runClassicMapTargetBuiltin(t, world, "ShaftState", "", asm.BuiltinGetElevatorStatus, 1, 21); got != 0xffffffff {
		t.Fatalf("GetElevatorStatus on a shaft = %#08x, want %#08x", got, uint32(0xffffffff))
	}
}
