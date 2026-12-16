package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/prand"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server"
)

func TestGameBallStartMarker417F50UsesCachedDWORD(t *testing.T) {
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	s := &Server{Server: world}
	if err := s.Types.ReadObjectType(&things.Thing{Name: "GameBallStart"}); err != nil {
		t.Fatal(err)
	}
	typeIndex := uint16(s.Types.IndByID("GameBallStart"))
	if typeIndex == 0 {
		t.Fatal("missing GameBallStart type")
	}
	marker := &server.Object{TypeInd: typeIndex}
	cachedMarker := &server.Object{TypeInd: typeIndex + 1, ObjNext: marker}
	s.Objs.SetObjects(cachedMarker)
	s.Rand.Logic = prand.New(4095)

	if got := s.gameBallStartMarker_417F50(); got != marker || s.gameBallStartType_6552BC != uint32(typeIndex) || s.Rand.Logic.Index() != 0 {
		t.Fatalf("first selection = %p, type %d, RNG index %d", got, s.gameBallStartType_6552BC, s.Rand.Logic.Index())
	}
	s.gameBallStartType_6552BC = uint32(cachedMarker.TypeInd)
	if got := s.gameBallStartMarker_417F50(); got != cachedMarker || s.Rand.Logic.Index() != 1 {
		t.Fatalf("cached selection = %p, RNG index %d", got, s.Rand.Logic.Index())
	}
	s.gameBallStartType_6552BC = 0x10000 | uint32(cachedMarker.TypeInd)
	if got := s.gameBallStartMarker_417F50(); got != nil || s.Rand.Logic.Index() != 1 {
		t.Fatalf("oversized cached type selected %p, RNG index %d", got, s.Rand.Logic.Index())
	}
}

func TestGameBallCameras41807ARetargetOnlyPlayerUnits(t *testing.T) {
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	s := &Server{Server: world}
	previous, replacement, other := new(server.Object), new(server.Object), new(server.Object)

	withoutUnit := s.Players.ResetInd(0)
	withoutUnit.CameraFollow(previous)
	watching := s.Players.ResetInd(1)
	watching.CameraFollow(previous)
	watching.PlayerUnit = &server.Object{
		ObjClass:   object.ClassPlayer,
		UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: watching}),
	}
	unrelated := s.Players.ResetInd(2)
	unrelated.CameraFollow(other)
	unrelated.PlayerUnit = &server.Object{
		ObjClass:   object.ClassPlayer,
		UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: unrelated}),
	}

	s.retargetGameBallCameras_41807A(previous, replacement)
	if withoutUnit.CameraTarget() != previous || watching.CameraTarget() != replacement || unrelated.CameraTarget() != other {
		t.Fatal("FlagBall replacement selected the wrong camera targets")
	}
}
