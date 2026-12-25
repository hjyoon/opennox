package legacy

import (
	"encoding/binary"
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapPolygonsStayWithTheOwningWorld(t *testing.T) {
	InitBlobData()
	active, owner := new(server.Server), new(server.Server)
	previousServer, flags := GetServer, noxflags.GetGame()
	previousPolygonLimit, previousVertexLimit := worldWordStorage.nextMapPolygonIndex_595BC0, legacyWords.nextMapPolygonVertexIndex_595BC4
	previousRemap := mapPolygonVertexRemapHead_663EB8
	ray := memmap.PtrUint32(0x5D4594, mapPolygonRaySequenceOffset_663EC4)
	previousRay := *ray
	previousQuestCount := legacyWords.questRegionCount_750434
	previousStoredCount := *legacyQuestStateWord(questPreviousRegionCountOffset_750438)
	t.Cleanup(func() {
		GetServer = previousServer
		noxflags.ResetGame()
		noxflags.SetGame(flags)
		worldWordStorage.nextMapPolygonIndex_595BC0, legacyWords.nextMapPolygonVertexIndex_595BC4 = previousPolygonLimit, previousVertexLimit
		clearMapPolygonVertexRemaps_420C70()
		mapPolygonVertexRemapHead_663EB8, *ray = previousRemap, previousRay
		legacyWords.questRegionCount_750434 = previousQuestCount
		*legacyQuestStateWord(questPreviousRegionCountOffset_750438) = previousStoredCount
	})
	GetServer = func() Server { return &mapgenWallTestServer{srv: active} }
	noxflags.UnsetGame(noxflags.GameMapEditor)
	worldWordStorage.nextMapPolygonIndex_595BC0, legacyWords.nextMapPolygonVertexIndex_595BC4 = 1, 1
	mapPolygonVertexRemapHead_663EB8 = nil
	for i := 1; i <= 2; i++ {
		record := mapPolygonByIndex(uint32(i))
		previous, vertices, script := *record, mapPolygonVertexData[i], mapPolygonScriptData[i]
		*record = mapPolygonRecord{}
		record.Handlers[0].Func, record.Handlers[1].Func = -1, -1
		mapPolygonVertexData[i], mapPolygonScriptData[i] = nil, nil
		t.Cleanup(func() {
			if ptr := mapPolygonVertexData[i]; ptr != nil && ptr != vertices {
				alloc.Free(ptr)
			}
			*record, mapPolygonVertexData[i], mapPolygonScriptData[i] = previous, vertices, script
		})
	}
	for i := uint32(1); i <= 4; i++ {
		vertex := mapPolygonVertexByIndex(i)
		previous := *vertex
		t.Cleanup(func() { *vertex = previous })
	}
	read := func(world *server.Server, name string, offset float32, zone byte, version uint16) {
		t.Helper()
		wire := binary.LittleEndian.AppendUint16(nil, version)
		wire = binary.LittleEndian.AppendUint32(wire, 4)
		for i, vertex := range [][2]float32{{0, 0}, {100, 0}, {100, 100}, {0, 100}} {
			for _, value := range [3]uint32{uint32(11 + i), math.Float32bits(offset + vertex[0]), math.Float32bits(offset + vertex[1])} {
				wire = binary.LittleEndian.AppendUint32(wire, value)
			}
			if version < 3 {
				wire = binary.LittleEndian.AppendUint32(wire, 0)
			}
		}
		wire = binary.LittleEndian.AppendUint32(wire, 1)
		wire = append(wire, byte(len(name)))
		wire = append(wire, name...)
		if version < 3 {
			wire = append(wire, []byte{0, 0, 0, 0, 19, 0, 0, 0, 27, 0, 0, 0, 42, 0, 0, 0}...)
		} else {
			wire = append(wire, 19, 27, 42)
		}
		wire = append(wire, zone, 4, 0)
		for i := uint32(11); i <= 14; i++ {
			wire = binary.LittleEndian.AppendUint32(wire, i)
		}
		if version >= 2 {
			wire = append(wire, scriptHandlerNameRecordForTest("OwnerEnter", 17)...)
			wire = append(wire, scriptHandlerNameRecordForTest("OwnerExit", 0)...)
		}
		if version >= 4 {
			wire = binary.LittleEndian.AppendUint32(wire, MapPolygonSecretFlag)
		}
		path := filepath.Join(t.TempDir(), "polygon-section.bin")
		if err := os.WriteFile(path, wire, 0o600); err != nil {
			t.Fatal(err)
		}
		stream, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer stream.Close()
		if err := ReadWriteMapPolygonsInWorld_428CD0(stream, nil, world); err != nil {
			t.Fatal(err)
		}
	}
	checkActiveWallZone := func() {
		t.Helper()
		tile := &server.Wall{GridX: 5, GridY: 6}
		if got := mapWallZone(tile, 100, mapPolygonsInWorld(active)); got != 11 {
			t.Errorf("wall at (5, 6) has audio zone %d, want 11", got)
		}
	}
	read(active, "active-region", 100, 11, 1)
	checkActiveWallZone()
	noxflags.SetGame(noxflags.GameMapEditor)
	mapPolygonsInWorld(owner).setQuestRegionCount(7)
	read(owner, "other-region", 500, 37, 4)
	checkActiveWallZone()
	if owner.Map.Polygons.QuestRegionCount != 1 || owner.Map.Polygons.PreviousQuestRegionCount != 7 || legacyWords.questRegionCount_750434 != 0 {
		t.Fatal("loading a secret polygon changed another world's Quest region count")
	}
	table := mapPolygonsInWorld(owner)
	polygon, index := table.nextRecord(1)
	if polygon == nil || polygon.AudioZone != 37 || polygon.Bounds != [4]int32{500, 500, 600, 600} || polygon.Flags != MapPolygonSecretFlag {
		t.Fatalf("owner polygon = %+v", polygon)
	}
	if names := table.scriptNames(polygon, index); names == nil || alloc.GoStringS(names[0][:]) != "OwnerEnter" || polygon.Handlers[0].Flags != 17 {
		t.Fatalf("owner callback names = %v, flags = %d", names, polygon.Handlers[0].Flags)
	}
	point := types.Ptf(551, 557)
	activeRay := *ray
	if got := owner.AudioEventZone501C00(&point, nil, AudioEventZoneRuntimeInWorld_501C00(owner)); got != 37 || *ray != activeRay {
		t.Errorf("owner sound zone = %d, shared ray = %d, want 37 and %d", got, *ray, activeRay)
	}
	drawable := &client.Drawable{WorldPosition: image.Pt(551, 557)}
	front := &client.Client{Server: owner}
	if got := ClientMinimapZoneInWorld_472540(drawable, front); got != 37 || front.MinimapPolygonIndex_6E000C != 1 {
		t.Errorf("owner minimap zone = %d, previous polygon = %d", got, front.MinimapPolygonIndex_6E000C)
	}

	path := filepath.Join(t.TempDir(), "saved-polygons.bin")
	file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	if err := ReadWriteMapPolygonsInWorld_428CD0(file, nil, owner); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	saved, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	reloaded := new(server.Server)
	if err := ReadWriteMapPolygonsInWorld_428CD0(saved, nil, reloaded); err != nil {
		t.Fatal(err)
	}
	reloadedTable := mapPolygonsInWorld(reloaded)
	reloadedPolygon, reloadedIndex := reloadedTable.nextRecord(1)
	if reloadedPolygon == nil || reloadedTable.recordLimit() != 2 || *reloadedPolygon != *polygon {
		t.Fatalf("saved owner polygon = %+v, want just %+v", reloadedPolygon, polygon)
	}
	if names := reloadedTable.scriptNames(reloadedPolygon, reloadedIndex); names == nil || alloc.GoStringS(names[1][:]) != "OwnerExit" {
		t.Fatalf("saved owner callback names = %v", names)
	}
	ResetMapPolygonsInWorld_421B10(owner)
	if polygon.Active != 0 || table.recordLimit() != 1 || table.findAt(&[2]int32{551, 557}, 0, false) != nil {
		t.Fatal("reset left the owner's polygon active")
	}
	checkActiveWallZone()
}
