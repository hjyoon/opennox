package server

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

func monsterConversationFixture547210(t *testing.T) (*Server, *Object, MonsterMainRuntime547210, *int) {
	t.Helper()
	oldFlags := noxflags.GetGame()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeCoop)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	s := unitFollowTestServer5158C0(t)
	s.SetTickRate(30)
	player := &Player{CursorVec: image.Pt(300, 300)}
	host := &Object{
		ObjClass:   object.ClassPlayer,
		UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: player}),
	}
	s.Players.SetHost(player, host)
	unit := passiveMonsterTestObject547210(t)
	unit.serverHandle = s.handle
	unit.XStatusFlags = 0x10
	unit.WorldPosition = types.Ptf(300, 300)
	update := unit.UpdateDataMonster()
	update.AIStack[0].Action = uint32(ai.ACTION_GUARD)
	sounds := &[2]uint32{0, 1234}
	update.SoundSet = unsafe.Pointer(&sounds[0])
	count := new(int)
	runtime := MonsterMainRuntime547210{
		GUICursorActive:    func() bool { return false },
		FindObjectAtCursor: func(*Object) *Object { return unit },
		AudioEvent: func(id uint32, source *Object) {
			if id != sounds[1] || source != unit {
				t.Fatalf("hover audio = %d/%p, want %d/%p", id, source, sounds[1], unit)
			}
			*count++
		},
	}
	return s, unit, runtime, count
}

func TestMonsterMainConversation547210HeldCursorDoesNotReplaySound(t *testing.T) {
	s, unit, runtime, count := monsterConversationFixture547210(t)
	update := unit.UpdateDataMonster()
	if !s.monsterMainConversation547210(unit, update, runtime) {
		t.Fatal("first hover did not enter conversation")
	}
	before := *update
	for frame := uint32(1); frame <= 180; frame++ {
		s.SetFrame(frame)
		if s.monsterMainConversation547210(unit, update, runtime) {
			t.Errorf("held cursor re-entered conversation at frame %d", frame)
			break
		}
	}
	if *count != 1 || *update != before {
		t.Fatalf("held cursor changed conversation: audio calls %d, stack index %d (want one call and unchanged index %d)", *count, update.AIStackIndex, before.AIStackIndex)
	}
}

func TestPlayerReleaseClearsSuspendedMonsterActionTargets(t *testing.T) {
	s, npc, runtime, _ := monsterConversationFixture547210(t)
	s.Objs.init(s.handle)
	if !s.Objs.Init(1) {
		t.Fatal("create object pool")
	}
	t.Cleanup(s.Objs.FreeObjects)
	host := s.Players.Host()
	hostUpdate := s.Players.HostUnit().UpdateData
	hostUnit := s.Objs.NewObject(&ObjectType{class: object.ClassPlayer})
	if hostUnit == nil {
		t.Fatal("allocate the local player unit")
	}
	hostUnit.UpdateData = hostUpdate
	host.PlayerUnit = hostUnit
	s.Players.SetHost(host, hostUnit)
	s.Objs.List = npc
	update := npc.UpdateDataMonster()
	if !s.monsterMainConversation547210(npc, update, runtime) {
		t.Fatal("NPC did not enter the conversation")
	}
	face := update.AIStackHead()
	if face.Type() != ai.ACTION_FACE_OBJECT || face.ArgObj(0) != hostUnit {
		t.Fatal("NPC did not acquire the local player as its face target")
	}
	// A suspended NPC can keep the action until after the player slot has
	// been returned to the pool. A newly staged monster can do the same.
	npc.ObjFlags |= object.FlagNoUpdate
	update.PreferredEnemy = hostUnit
	staged := passiveMonsterTestObject547210(t)
	s.Objs.Pending = staged
	wait, move := &staged.UpdateDataMonster().AIStack[0], &staged.UpdateDataMonster().AIStack[1]
	address := uintptr(unsafe.Pointer(hostUnit))
	*wait = AIStackItem{Action: uint32(ai.ACTION_WAIT), Args: [4]uintptr{address}}
	*move = AIStackItem{Action: uint32(ai.ACTION_MOVE_TO), Args: [4]uintptr{1, 2, address}}
	staged.UpdateDataMonster().AIStackIndex = 1
	host.PlayerUnit = nil
	s.Objs.FreeObject(hostUnit)

	if face.Type() != ai.ACTION_FACE_OBJECT || face.Args[0] != 0 || update.PreferredEnemy != nil {
		t.Error("suspended conversation retained a released player reference")
	}
	if move.Args != [4]uintptr{1, 2, 0, 0} || wait.Args[0] != address {
		t.Error("release failed to distinguish an object target from inlined action data")
	}
	if replacement := s.Objs.NewObject(&ObjectType{}); replacement != hostUnit {
		t.Fatal("the pool slot was not reused")
	}
	if face.Args[0] != 0 || move.Args[2] != 0 {
		t.Fatal("an AI action became bound to the replacement object")
	}
}

func TestMonsterMainConversation547210OriginalWaitActionGate(t *testing.T) {
	// GAME.EXE 005472D7 calls 0050A0D0 with literal 2, not 41. Check
	// both the current action and a scheduled wait below FACE_OBJECT.
	for _, tc := range []struct {
		name   string
		action uint32
		head   bool
		want   bool
	}{
		{"relative wait head", 2, true, false},
		{"scheduled relative wait", 2, false, false},
		{"time dependency head", 41, true, true},
		{"scheduled time dependency", 41, false, true},
		{"absolute wait", 1, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, unit, runtime, count := monsterConversationFixture547210(t)
			update := unit.UpdateDataMonster()
			update.AIStackIndex = 1
			update.AIStack[1].Action = tc.action
			if !tc.head {
				update.AIStackIndex = 2
				update.AIStack[2].Action = uint32(ai.ACTION_FACE_OBJECT)
			}
			before := *update
			if got := s.monsterMainConversation547210(unit, update, runtime); got != tc.want {
				t.Fatalf("action %d at head=%v: conversation = %v, want %v", tc.action, tc.head, got, tc.want)
			}
			if !tc.want && (*count != 0 || *update != before) {
				t.Fatal("relative wait guard changed state or played audio")
			}
			if tc.want && *count != 1 {
				t.Fatalf("accepted hover played %d sounds, want one", *count)
			}
		})
	}
}

func TestMonsterMainConversationImpossible547210OriginalWaitActionGate(t *testing.T) {
	// The eligibility predicate must agree with the literal action 2 check
	// in GAME.EXE 005472D7, even while FACE_OBJECT is the current action.
	for _, tc := range []struct {
		name   string
		action uint32
		head   bool
		want   bool
	}{
		{"relative wait head", 2, true, true},
		{"scheduled relative wait", 2, false, true},
		{"time dependency head", 41, true, false},
		{"scheduled time dependency", 41, false, false},
		{"absolute wait", 1, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, unit, _, _ := monsterConversationFixture547210(t)
			update := unit.UpdateDataMonster()
			update.AIStackIndex = 1
			update.AIStack[1].Action = tc.action
			if !tc.head {
				update.AIStackIndex = 2
				update.AIStack[2].Action = uint32(ai.ACTION_FACE_OBJECT)
			}
			before := *update
			if got := s.monsterMainConversationImpossible547210(unit, update); got != tc.want {
				t.Fatalf("action %d at head=%v: conversation impossible = %v, want %v", tc.action, tc.head, got, tc.want)
			}
			if *update != before {
				t.Fatal("conversation eligibility check changed the AI stack")
			}
		})
	}
}
