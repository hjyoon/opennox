package legacy

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestMapStaging503F40ReadsOwnershipDuringCleanup(t *testing.T) {
	previousState := *mapStaging
	previousRelease := game4SupportReleaseService
	mappedWords := memmap.Slice(0x5D4594, stagedMapWallOriginOffset_75AD90)[:0x75ADEC-0x75AD90]
	previousWords := slices.Clone(mappedWords)
	t.Cleanup(func() {
		*mapStaging = previousState
		game4SupportReleaseService = previousRelease
		copy(mappedWords, previousWords)
	})

	firstWaypoint := &mapStagedWaypoint{waypoint: &server.Waypoint{}}
	secondWaypoint := &mapStagedWaypoint{waypoint: &server.Waypoint{}}
	firstWaypoint.next = secondWaypoint
	tile := &mapStagedFloorTile{layer: &mapStagedFloorLayer{}}
	firstSecret, secondSecret := new(byte), new(byte)
	firstWall := &mapStagedWall{wall: &server.Wall{WallFlags: wall.FlagSecret, ServerAttachment: unsafe.Pointer(firstSecret)}}
	secondWall := &mapStagedWall{wall: &server.Wall{WallFlags: wall.FlagSecret, ServerAttachment: unsafe.Pointer(secondSecret)}}
	firstWall.next = secondWall
	var archivePath, stagingPath byte
	*mapStaging = mapStagingState{
		waypointHead: firstWaypoint,
		tileHead:     tile,
		wallHead:     firstWall,
		archivePath:  unsafe.Pointer(&archivePath),
		stagingPath:  unsafe.Pointer(&stagingPath),
	}

	var freed []unsafe.Pointer
	game4SupportReleaseService = func(p unsafe.Pointer) {
		freed = append(freed, p)
		switch p {
		case unsafe.Pointer(firstWaypoint), unsafe.Pointer(firstWall.wall):
			mapStaging.placementFlag = 1
		case unsafe.Pointer(tile):
			mapStaging.placementFlag = 0
		}
	}
	FreeMapStaging_503F40(&server.Server{})
	want := []unsafe.Pointer{
		unsafe.Pointer(firstWaypoint.waypoint), unsafe.Pointer(firstWaypoint), unsafe.Pointer(secondWaypoint),
		unsafe.Pointer(tile.layer), unsafe.Pointer(tile),
		unsafe.Pointer(firstSecret), unsafe.Pointer(firstWall.wall), unsafe.Pointer(firstWall),
		unsafe.Pointer(secondWall.wall), unsafe.Pointer(secondWall),
	}
	if !slices.Equal(freed, want) {
		t.Fatalf("free order = %p, want %p", freed, want)
	}
	if mapStaging.placementFlag != 0 || mapStaging.objectHead != nil || mapStaging.waypointHead != nil || mapStaging.tileHead != nil || mapStaging.wallHead != nil {
		t.Fatal("staging lists or placement flag survived cleanup")
	}
}
