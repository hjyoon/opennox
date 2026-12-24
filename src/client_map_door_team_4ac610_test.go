//go:build !server

package opennox

import (
	"encoding/binary"
	"image"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestClientMapDoorAndTeamUseReceivingWorld_4AC610(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_MAP_DOOR_TEAM_OWNER_CHILD") {
		return
	}
	const doorName, teamThing = "Door", "TeamProbe"
	const angle, lockKind = 0, 3
	door := binary.LittleEndian.AppendUint32(testLegacyMapObjectPayload(), angle)
	door = binary.LittleEndian.AppendUint32(door, lockKind)
	doorMap := writeClientMapObjectTestMap(t, doorName, door)
	teamMap := writeClientMapObjectTestMap(t, teamThing, testExtendedMapObjectPayload(2))

	for _, scenario := range []struct {
		name     string
		existing bool
	}{
		{"existing wall", true},
		{"creating a wall", false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			receiving := newClientMapObjectTestClient(t, doorName, teamThing)
			other := newClientMapObjectTestClient(t, doorName, teamThing)
			for _, c := range []*Client{receiving, other} {
				c.Things.TypeByID(doorName).ObjClass |= object.ClassDoor
				if c.srv.Walls.InitHigh() == 0 {
					t.Fatal("initialize wall grid")
				}
				t.Cleanup(c.srv.Walls.Free)
			}
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameClient)
			noxClient, noxServer = other, other.srv
			mapObjectTypeCodes_6896C0 = make([]uint16, receiving.Things.TypesCnt())

			dx, dy := client.DoorDirectionVector_5B6E58(angle)
			grid := image.Pt(int((72+dx/2)/23), int((98+dy/2)/23))
			otherWall := other.srv.Walls.CreateAtGrid(grid)
			if otherWall == nil {
				t.Fatal("prepare unrelated wall")
			}
			otherWall.AudioZoneWord = 0xcd55
			var wantZone uint16 = 1
			if scenario.existing {
				existing := receiving.srv.Walls.CreateAtGrid(grid)
				if existing == nil {
					t.Fatal("prepare receiving wall")
				}
				existing.AudioZoneWord = 0xab27
				wantZone = 0xab01
			}
			if err := receiving.readClientMapSections_4AC432(doorMap); err != nil {
				t.Fatal(err)
			}
			drawable := receiving.Objs.DrawableHead_6D3DC0
			if drawable == nil || drawable.UnionDoor().LockKind != lockKind {
				t.Fatalf("received locked door = %v", drawable)
			}
			doorWall := receiving.srv.Walls.GetWallAtGridIncludingDoors_4105E0(grid)
			if doorWall == nil {
				t.Errorf("receiving wall missing at %v", grid)
			} else if doorWall.ClientDoorDrawable != drawable.C() || !doorWall.WallFlags.HasAny(wall.FlagDoor) || doorWall.AudioZoneWord != wantZone {
				t.Errorf("receiving wall door=%p, flags=%v, zone=%#x", doorWall.ClientDoorDrawable, doorWall.WallFlags, doorWall.AudioZoneWord)
			}
			if otherWall.ClientDoorDrawable != nil || otherWall.WallFlags.HasAny(wall.FlagDoor) || otherWall.AudioZoneWord != 0xcd55 {
				t.Errorf("unrelated wall was changed: door=%p, flags=%v, zone=%#x", otherWall.ClientDoorDrawable, otherWall.WallFlags, otherWall.AudioZoneWord)
			}
			if err := receiving.readClientMapSections_4AC432(teamMap); err != nil {
				t.Fatal(err)
			}
			member := receiving.Objs.DrawableHead_6D3DC0
			if member == nil || member == drawable || !receiving.srv.Teams.ContainsObject(&member.TeamVal, 2) {
				t.Error("receiving team is missing the map object")
			}
			if other.srv.Teams.ByID(2) != nil {
				t.Error("unrelated world acquired a team from the map")
			}
		})
	}
}
