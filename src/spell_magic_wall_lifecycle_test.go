package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestMagicWallPoolMapAndSessionLifetime(t *testing.T) {
	var walls spellWall
	gameServer := &Server{}
	walls.initializeMagicWallPool_4FF730(gameServer)
	t.Cleanup(walls.releaseMagicWallPool_4FF770)
	pool := walls.magicWallPool_753968.Class
	if pool == nil {
		t.Fatal("missing magic wall pool")
	}
	staged := server.MagicWallSave{GridX: 16, GridY: 29, RestoreTileIndex: 4}
	walls.savedMagicWalls_753978 = []server.MagicWallSave{staged}
	walls.allocateMagicWall_4FFE80(nil, &server.Wall{}, 0, 0, 0, 0)
	if walls.activeMagicWalls_75396C == nil {
		t.Fatal("allocated wall was not linked")
	}

	walls.resetMagicWallPoolForMap_4FF790()
	if walls.activeMagicWalls_75396C != nil || walls.magicWallPool_753968.Class != pool {
		t.Fatal("map reset did not empty and retain the pool")
	}
	if len(walls.savedMagicWalls_753978) != 1 || walls.savedMagicWalls_753978[0] != staged {
		t.Fatal("map reset discarded the saved wall")
	}
	const originalCapacity = 480
	for i := range originalCapacity {
		if walls.magicWallPool_753968.NewObject() == nil {
			t.Fatalf("allocation %d of %d failed after map reset", i+1, originalCapacity)
		}
	}
	if walls.magicWallPool_753968.NewObject() != nil {
		t.Fatal("pool exceeded the original capacity")
	}

	walls.releaseMagicWallPool_4FF770()
	walls.resetMagicWallPoolForMap_4FF790()
	if walls.magicWallPool_753968.Class != nil || walls.activeMagicWalls_75396C != nil || walls.savedMagicWalls_753978 != nil {
		t.Fatal("session release did not clear the pool and saved walls")
	}
	walls.initializeMagicWallPool_4FF730(gameServer)
	if walls.magicWallPool_753968.NewObject() == nil {
		t.Fatal("next session could not allocate a magic wall")
	}
}
