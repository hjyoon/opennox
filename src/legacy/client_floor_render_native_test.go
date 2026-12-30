package legacy

import (
	"bytes"
	"encoding/binary"
	"image"
	"log/slog"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestCopyRGB555StampPixels_476D70(t *testing.T) {
	src := [8]byte{0x01, 0x12, 0x23, 0x34, 0x45, 0x56, 0x67, 0x78}
	for _, tc := range []struct {
		size, copied uint32
		last         uint16
	}{
		{0, 0, 0},
		{1, 0, 0},
		{2, 2, 0x1201},
		{3, 2, 0x1201},
		{4, 4, 0x1201},
		{5, 4, 0x1201},
		{6, 6, 0x5645},
		{7, 6, 0x5645},
		{8, 8, 0x5645},
	} {
		dst := [8]byte{}
		want := [8]byte{}
		copy(want[:], src[:tc.copied])
		last := copyRGB555StampPixels_476D70(unsafe.Pointer(&dst), unsafe.Pointer(&src), tc.size)
		if dst != want || last != tc.last {
			t.Errorf("size %d: got bytes %x and AX %04x, want %x and %04x", tc.size, dst, last, want, tc.last)
		}
	}
}

func TestFloorViewportProbeTruncatesLikeGAMEEXE_475A7B(t *testing.T) {
	for _, test := range []struct {
		center image.Point
		want   types.Pointf
	}{
		{image.Pt(767, 841), types.Ptf(767, 841)},
		{image.Pt(-21, 58), types.Ptf(-21, 58)},
		{image.Pt(0x1000003, -0x1000003), types.Ptf(0x1000002, -0x1000002)},
	} {
		if got := floorProbePoint_475A7B(test.center); got != test.want {
			t.Errorf("floor probe at %v = %v, want %v", test.center, got, test.want)
		}
	}
}

type floorViewportTestServer struct {
	Server
	world *server.Server
}

func (s floorViewportTestServer) S() *server.Server { return s.world }

func TestFloorViewportProbeUsesViewWorld_475A67(t *testing.T) {
	previousServer := GetServer
	previouslyDisabled := noxflags.HasEngine(noxflags.EngineNoFloorRendering)
	noxflags.UnsetEngine(noxflags.EngineNoFloorRendering)
	t.Cleanup(func() {
		GetServer = previousServer
		if previouslyDisabled {
			noxflags.SetEngine(noxflags.EngineNoFloorRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoFloorRendering)
		}
	})

	newWorld := func(tile int32) *server.Server {
		world := new(server.Server)
		world.Floor.Init()
		t.Cleanup(world.Floor.Free)
		world.Floor.Columns()[2][2].Lower.TileIndex = tile
		return world
	}
	active, empty := newWorld(15), newWorld(255)
	GetServer = func() Server { return floorViewportTestServer{world: active} }
	viewport := &noxrender.Viewport{World: image.Rectangle{Max: image.Pt(113, 121)}}

	if got := CanDrawFloorAtViewportCenter_475A67(viewport); got != 1 {
		t.Errorf("legacy floor probe = %d, want 1 for an active tile", got)
	}
	if got := CanDrawFloorAtViewportCenterInWorld_475A67(viewport, empty); got != 0 {
		t.Errorf("floor probe = %d, want 0 for tile index 255", got)
	}
	if got := CanDrawFloorAtViewportCenterInWorld_475A67(viewport, new(server.Server)); got != 0 {
		t.Errorf("floor probe = %d, want 0 for an unloaded world", got)
	}
	GetServer = func() Server {
		t.Fatal("explicit floor probe consulted the active map")
		return nil
	}
	if got := CanDrawFloorAtViewportCenterInWorld_475A67(viewport, active); got != 1 {
		t.Errorf("floor probe = %d, want 1 for the view's tile", got)
	}
	noxflags.SetEngine(noxflags.EngineNoFloorRendering)
	if got := CanDrawFloorAtViewportCenter_475A67(viewport); got != 0 {
		t.Errorf("floor probe = %d, want 0 when floor drawing is disabled", got)
	}
}

func TestFloorImageTableOwnership(t *testing.T) {
	previousTiles, previousCache := *floorTileStorage, floorCache
	previousEdgeCount := *thingEdgeCountCell411850()
	edgeDefinition := floorEdgeDefinitionAt_8623E0(0)
	edgeOwner := thingEdgeImageCell411850(0)
	previousEdgeDefinition, previousEdgeOwner := *edgeDefinition, *edgeOwner
	*floorTileStorage = floorTileState{}
	*thingEdgeCountCell411850() = 1
	*edgeDefinition, *edgeOwner = floorEdgeDefinitionPE32{}, nil
	t.Cleanup(func() {
		FreeFloorTileImages_485CF0()
		FreeFloorEdgeImages_485F30()
		*floorTileStorage, floorCache = previousTiles, previousCache
		*thingEdgeCountCell411850() = previousEdgeCount
		*edgeDefinition, *edgeOwner = previousEdgeDefinition, previousEdgeOwner
	})

	load := func(read func(*binfile.MemFile, []byte) int, metadataSize int, endMarker uint32) (int, int) {
		record := []byte{1, 0, 0, 0, 4, 'T', 'I', 'L', 'E'}
		record = append(record, make([]byte, metadataSize)...)
		record = binary.LittleEndian.AppendUint32(record, endMarker)
		data, _ := alloc.CloneSlice(record)
		file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
		defer file.Free()
		result := read(file, make([]byte, 256))
		offset, _ := file.CheckedOffset()
		return result, offset
	}
	if result, offset := load(readFloorTileImages_485B30, 16, thingSectionEnd); result != 0 || offset != 9 {
		t.Fatalf("unregistered floor image table returned %d at offset %d", result, offset)
	}

	tile := &floorTileStorage.Definitions[0]
	copy(tile.NameBuf[:], "TILE")
	floorTileStorage.Count = 1
	copy(edgeDefinition.Name[:], "TILE")
	for _, test := range []struct {
		name         string
		read         func(*binfile.MemFile, []byte) int
		owner        *unsafe.Pointer
		metadataSize int
	}{
		{"floor", readFloorTileImages_485B30, &tile.ImageReferences, 16},
		{"edge", readFloorEdgeImages_485D40, edgeOwner, 14},
	} {
		t.Run(test.name, func(t *testing.T) {
			if result, _ := load(test.read, test.metadataSize, thingSectionEnd); result != 1 || *test.owner == nil {
				t.Fatal("first image table was not installed")
			}
			firstOwner := *test.owner
			if test.name == "edge" {
				if result, _ := load(test.read, test.metadataSize, 0); result != 0 || *test.owner != firstOwner {
					t.Fatal("invalid END marker replaced the active table")
				}
			}
			if result, _ := load(test.read, test.metadataSize, thingSectionEnd); result != 1 || *test.owner == nil || *test.owner == firstOwner {
				t.Fatal("second image table was not installed")
			}
			if alloc.TryFreePtr(firstOwner) {
				t.Fatal("retired image table remained allocated")
			}
		})
	}

	t.Run("separate floor image tables", func(t *testing.T) {
		first, second := new(server.Server), new(server.Server)
		for _, world := range []*server.Server{first, second} {
			world.FloorTiles.Count = 1
			copy(world.FloorTiles.Definitions[0].NameBuf[:], "TILE")
			t.Cleanup(world.FloorTiles.FreeImages)
			read := func(file *binfile.MemFile, scratch []byte) int {
				return readFloorTileImages(world, nil, file, scratch)
			}
			if result, _ := load(read, 16, thingSectionEnd); result != 1 {
				t.Fatal("world image table was not installed")
			}
		}
		firstTile, secondTile := &first.FloorTiles.Definitions[0], &second.FloorTiles.Definitions[0]
		firstImages, secondImages := firstTile.ImageReferences, secondTile.ImageReferences
		if firstImages == nil || secondImages == nil || firstImages == secondImages {
			t.Fatal("two worlds share a floor image table")
		}
		floorCache.world, floorCache.valid = first, true
		ResetFloorDefinitionsInWorld_611C44(second)
		if !floorCache.valid || second.FloorTiles.Count != 0 || secondTile.ImageReferences != nil || alloc.TryFreePtr(secondImages) {
			t.Fatal("reloading the second catalog retained its images or dirtied the first world")
		}
		if firstTile.ImageReferences != firstImages {
			t.Fatal("reloading the second catalog replaced the first world's images")
		}
		FreeFloorTileImagesInWorld_485CF0(first)
		if floorCache.valid || firstTile.ImageReferences != nil || alloc.TryFreePtr(firstImages) {
			t.Fatal("freeing the first catalog retained its images or its raster")
		}
	})

	t.Run("separate edge image tables", func(t *testing.T) {
		first, second := new(server.Server), new(server.Server)
		for _, world := range []*server.Server{first, second} {
			world.FloorEdges.Count = 1
			copy(world.FloorEdges.Definitions[0].Name[:], "TILE")
			t.Cleanup(world.FloorEdges.FreeImages)
			read := func(file *binfile.MemFile, scratch []byte) int {
				return readFloorEdgeImages(world, nil, file, scratch)
			}
			if result, _ := load(read, 14, thingSectionEnd); result != 1 {
				t.Fatal("world edge image table was not installed")
			}
		}
		firstMasks, secondMasks := first.FloorEdges.ImageTables[0], second.FloorEdges.ImageTables[0]
		if firstMasks == nil || secondMasks == nil || firstMasks == secondMasks {
			t.Fatal("two worlds share an edge image table")
		}
		floorCache.world, floorCache.valid = first, true
		ResetFloorEdgeDefinitionsInWorld_611C48(second)
		if !floorCache.valid || first.FloorEdges.ImageTables[0] != firstMasks ||
			second.FloorEdges.Count != 0 || second.FloorEdges.ImageTables[0] != nil || alloc.TryFreePtr(secondMasks) {
			t.Fatal("the second world's edge reload affected another world or retained its masks")
		}
		FreeFloorEdgeImagesInWorld_485F30(first)
		if floorCache.valid || first.FloorEdges.ImageTables[0] != nil || alloc.TryFreePtr(firstMasks) {
			t.Fatal("freeing the first world's edge table retained its masks or raster")
		}
	})
}

func TestFloorSpansPreserveOffsetsAcrossBufferWrap(t *testing.T) {
	buf := make([]byte, 5)
	copyFloorSpan_481693(buf, -2, []byte{1, 2, 3, 4, 5, 6, 7, 8})
	if want := []byte{8, 4, 5, 6, 7}; !bytes.Equal(buf, want) {
		t.Fatalf("wrapped copy = %v, want %v", buf, want)
	}
	fillFloorSpan(buf, 9, 0x44332211, 7)
	if want := []byte{0x33, 0x33, 0x44, 0x11, 0x22}; !bytes.Equal(buf, want) {
		t.Fatalf("wrapped fill = %v, want %v", buf, want)
	}
}

func TestFloorFrameRestoresWrappedAndOverlappingObjectPixels(t *testing.T) {
	previous, start, end := floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0
	t.Cleanup(func() {
		floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0 = previous, start, end
	})
	want := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	buffer, free := alloc.MakeHigh(want, len(want))
	t.Cleanup(free)
	copy(buffer, want)
	p := unsafe.Pointer(&buffer[0])
	SetFloorBufferStart_973CA0(p)
	SetFloorBufferEnd_973CD0(unsafe.Add(p, len(buffer)))
	floorCache.active, floorCache.valid = true, true

	copyFloorStamp_476CCE(buffer, 6, []byte{11, 12, 13, 14})
	copyFloorStamp_476CCE(buffer, 1, []byte{21, 22, 23})
	if drawn := []byte{13, 21, 22, 23, 5, 6, 11, 12}; !bytes.Equal(buffer, drawn) {
		t.Fatalf("object pixels = %v, want %v", buffer, drawn)
	}
	EndFloorFrame()
	if !floorCache.valid || floorCache.active || len(floorCache.stampSpans) != 0 || len(floorCache.terrainBeforeStamps) != 0 || !bytes.Equal(buffer, want) {
		t.Fatalf("terrain after restoring the frame = %v, want %v", buffer, want)
	}

	SetFloorBufferStart_973CA0(nil)
	SetFloorBufferEnd_973CD0(nil)
	if floorCache.valid || floorTileBuffer() != nil {
		t.Fatal("releasing the floor buffer should invalidate the cache")
	}
}

func TestFloorStampUsesSignedHeightOffsets(t *testing.T) {
	drawable := client.Drawable{
		WorldPosition:            image.Pt(120, 150),
		ImageAnchorAndBoundsFlag: 0x10000 | 12<<8 | 9,
		Elevation:                0xfff4,
		SpriteZOffset:            0xfff7,
	}
	x, y := floorStampWorldPosition_476B66(&drawable, -7, 11)
	if got, want := image.Pt(int(x), int(y)), image.Pt(104, 170); got != want {
		t.Fatalf("floor stamp position = %v, want %v", got, want)
	}
}

func TestFloorStampUsesFrameArchiveAndDWORDOffsets_476AE0(t *testing.T) {
	const width, height = 8, 6
	previousCache, start, end := floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0
	previousWords, display := legacyWords, *clientDisplayStorageNative
	previousPass, previousClient := FloorStampPass_5ACD44(), GetClient
	t.Cleanup(func() {
		floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0 = previousCache, start, end
		legacyWords, *clientDisplayStorageNative = previousWords, display
		legacyAddressableWords.floorStampPass_5ACD44 = previousPass
		GetClient = previousClient
	})
	handles.Init()
	t.Cleanup(handles.Release)
	render := &shopTradeTestRender{
		meterRasterTestRenderer: meterRasterTestRenderer{NoxRender: noxrender.NewRender(slog.Default(), nil)},
		images:                  make(map[*noxrender.Image]string),
	}
	t.Cleanup(render.GetBag().Free)
	img := loadRenderTestImages(t, render, []string{"floor-stamp"})[0]
	GetClient = func() Client {
		t.Fatal("floor stamp consulted the global client")
		return nil
	}

	buffer := make([]byte, width*height*2)
	p := unsafe.Pointer(&buffer[0])
	SetFloorBufferStart_973CA0(p)
	SetFloorBufferEnd_973CD0(unsafe.Add(p, len(buffer)))
	SetFloorBufferWorldX_973CB8(0)
	SetFloorBufferWorldY_973CBC(0)
	SetFloorBufferWrapX_973CC8(0)
	SetFloorBufferWrapY_973CCC(0)
	clientDisplayStorageNative.floorBufferPixelWidth_973CA4 = width
	clientDisplayStorageNative.floorBufferPixelHeight_973CAC = height
	clientDisplayStorageNative.floorBufferByteStride_973CA8 = width * 2
	legacyAddressableWords.floorStampPass_5ACD44 = 0
	floorCache.active, floorCache.bag = true, render.GetBag()
	drawable := &client.Drawable{
		WorldPosition: image.Pt(1, 1),
		DrawFuncPtr:   clientDrawParserIDs.static,
		DrawData:      unsafe.Pointer(&staticDrawRecord{image: img.C()}),
	}
	clearTerrain := bytes.Clone(buffer)
	StampDrawableIntoFloor_476AE0(nil, drawable)
	if bytes.Equal(buffer, clearTerrain) {
		t.Fatal("floor stamp did not draw the sprite from the active frame archive")
	}
	EndFloorFrame()
	if !bytes.Equal(buffer, clearTerrain) {
		t.Fatal("floor stamp was not restored after the frame")
	}

	SetFloorBufferWrapY_973CCC(-0x80000000)
	sprite := make([]byte, 17)
	binary.LittleEndian.PutUint32(sprite, 2)
	binary.LittleEndian.PutUint32(sprite[4:], 1)
	sprite = append(sprite, 1, 0, 2, 0, 2, 2, 0x34, 0x12, 0x78, 0x56)
	stampFloorSpritePixels_476B61(buffer, sprite, drawable)
	want := bytes.Clone(clearTerrain)
	copy(want[width*2+2:], []byte{0x34, 0x12, 0x78, 0x56})
	if !bytes.Equal(buffer, want) {
		t.Fatalf("unexpected terrain after the zero-length runs and wrapped row offset")
	}
}

func TestFloorEdgeMaskContinuesAfterEmptyRuns_481A5D(t *testing.T) {
	const stride, row = 64, 1
	display := clientDisplayStorageNative
	prevWords, prevStride := legacyWords, display.floorBufferByteStride_973CA8
	shift := memmap.PtrUint8(0x973F18, FloorPixelByteShiftOffset_975D28)
	source := memmap.PtrUint32(FloorTileRowTablesBase_973CE0, FloorTileRowSourceStartsOffset_973CE0+4*row)
	start := memmap.PtrUint32(FloorTileRowTablesBase_973CE0, FloorTileRowStartXOffset_973DA0+4*row)
	width := memmap.PtrUint32(FloorTileRowTablesBase_973CE0, FloorTileRowWidthOffset_973E60+4*row)
	prevShift, prevSource, prevStart, prevWidth := *shift, *source, *start, *width
	t.Cleanup(func() {
		legacyWords, display.floorBufferByteStride_973CA8 = prevWords, prevStride
		*shift, *source, *start, *width = prevShift, prevSource, prevStart, prevWidth
	})
	display.floorBufferByteStride_973CA8 = stride
	SetFloorBufferWorldX_973CB8(0)
	SetFloorBufferWorldY_973CBC(0)
	SetFloorBufferWrapX_973CC8(0)
	SetFloorBufferWrapY_973CCC(0)
	*shift, *source, *start, *width = 1, 1, 22, 3

	buffer := make([]byte, stride*2)
	mask := []byte{row, row, 1, 0, 2, 0, 3, 0, 2, 1, 0x34, 0x12, 1, 1, 3, 1}
	texture := []byte{0, 0, 0x11, 0x11, 0x22, 0x22, 0x78, 0x56}
	applyFloorEdgeMask_4819D2(buffer, image.Point{}, mask, texture)
	first := stride + int(*start)*2
	if got, want := buffer[first:first+6], []byte{0x34, 0x12, 0, 0, 0x78, 0x56}; !bytes.Equal(got, want) {
		t.Errorf("edge row = %x, want %x", got, want)
	}
}

func TestFloorEdgeMarksUsageBeforeResolvingMask(t *testing.T) {
	buffer := []byte{1, 2, 3, 4}
	var emptyReference noxrender.ImageHandle
	priorCache, priorStart, priorEnd := floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0
	priorTile, priorCount := floorTileStorage.Definitions[0], floorTileStorage.Count
	priorEdgeImages := clientDisplayStorageNative.floorEdgeImageTables_862400[0]
	edgeIndexOffset := memmap.PtrUint16(0x85B3FC, floorEdgeImageBaseIndexOffset_86240E)
	edgeUsed := memmap.PtrUint32(0x5D4594, usedFloorEdgeFlagsOffset_83C8E0)
	priorIndex, priorUsage := *edgeIndexOffset, *edgeUsed
	t.Cleanup(func() {
		floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0 = priorCache, priorStart, priorEnd
		floorTileStorage.Definitions[0], floorTileStorage.Count = priorTile, priorCount
		clientDisplayStorageNative.floorEdgeImageTables_862400[0] = priorEdgeImages
		*edgeIndexOffset, *edgeUsed = priorIndex, priorUsage
	})
	start := unsafe.Pointer(&buffer[0])
	SetFloorBufferStart_973CA0(start)
	SetFloorBufferEnd_973CD0(unsafe.Add(start, len(buffer)))
	floorTileStorage.Count = 1
	floorTileStorage.Definitions[0].ImageReferences = unsafe.Pointer(&emptyReference)
	floorTileStorage.Definitions[0].ImageIndexOffset = 0
	clientDisplayStorageNative.floorEdgeImageTables_862400[0] = unsafe.Pointer(&emptyReference)
	*edgeIndexOffset, *edgeUsed = 0, 0

	resources := floorRenderResourcesForWorld(nil, nil)
	drawTexturedFloorEdge_481900(&resources, &image.Point{}, &tileListNativeNode411350{})
	if *edgeUsed != 1 || !bytes.Equal(buffer, []byte{1, 2, 3, 4}) {
		t.Fatalf("missing edge mask left usage %d and pixels %v", *edgeUsed, buffer)
	}
}

func TestFloorBufferUsesNativeRangeUntilRelease(t *testing.T) {
	buffer, free := alloc.MakeHigh([]byte{1, 2, 3, 4}, 4)
	defer free()
	start, end := floorBufferStart_973CA0, floorBufferEnd_973CD0
	defer func() {
		SetFloorBufferStart_973CA0(start)
		SetFloorBufferEnd_973CD0(end)
	}()

	p := unsafe.Pointer(&buffer[0])
	SetFloorBufferStart_973CA0(p)
	SetFloorBufferEnd_973CD0(unsafe.Add(p, len(buffer)))
	if got := floorTileBuffer(); !bytes.Equal(got, buffer) || &got[0] != &buffer[0] {
		t.Fatalf("floor buffer view = %v, want a view of %v", got, buffer)
	}
	SetFloorBufferStart_973CA0(nil)
	SetFloorBufferEnd_973CD0(nil)
	if got := floorTileBuffer(); got != nil {
		t.Fatalf("released floor buffer view = %v", got)
	}
}

func TestFloorCacheScrollsOriginalEnteringStrips_481CBF(t *testing.T) {
	const columns, rows = 6, 5
	const stride, height = columns * floorGridStep * 2, rows * floorGridStep
	bank, freeBank := alloc.NewHigh([worldTileCapacity][worldTileCapacity]worldTileCell411160{})
	pointers, freePointers := alloc.NewHigh([worldTileCapacity]*worldTileCell411160{})
	handle, freeHandle := alloc.NewHigh(noxrender.ImageHandle(nil))
	buffer, freeBuffer := alloc.MakeHigh([]byte(nil), stride*height)
	t.Cleanup(freeBank)
	t.Cleanup(freePointers)
	t.Cleanup(freeHandle)
	t.Cleanup(freeBuffer)
	for x := range bank {
		pointers[x] = &bank[x][0]
		for y := range bank[x] {
			bank[x][y] = worldTileCell411160{
				LayerFlags: byte((x + 3*y) % 4),
				Upper:      floorTileFields{TileIndex: int32((x + y) % 3)},
				Lower:      floorTileFields{TileIndex: int32((x*2 + y) % 3)},
			}
		}
	}
	for i := range buffer {
		buffer[i] = byte(i % 251)
	}

	beforeCache, beforeStart, beforeEnd := floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0
	beforeWorld, beforeDisplay, beforeTiles := worldOwnerStorage.floorTileRows_85B7C0, *clientDisplayStorageNative, *floorTileStorage
	beforeWords := legacyWords
	beforeCounter := legacyAddressableWords.floorStampPass_5ACD44
	beforeTileDraw, beforeEdgeDraw := floorTileDraw_5ACD3C, floorEdgeDraw_5ACD40
	beforeTexturedFloors := Get_nox_client_texturedFloors_154956
	Get_nox_client_texturedFloors_154956 = func() bool { return false }
	shift := memmap.PtrUint8(0x973F18, 7696)
	beforeShift := *shift
	table := memmap.Slice(0x973CE0, 0)
	tileUsage := memmap.PtrT[[176]uint32](0x85B3FC, 228)
	edgeUsage := memmap.PtrT[[64]uint32](0x5D4594, 2523980)
	beforeTable, beforeTileUsage, beforeEdgeUsage := bytes.Clone(table), *tileUsage, *edgeUsage
	t.Cleanup(func() {
		floorCache, floorBufferStart_973CA0, floorBufferEnd_973CD0 = beforeCache, beforeStart, beforeEnd
		worldOwnerStorage.floorTileRows_85B7C0, *clientDisplayStorageNative, *floorTileStorage = beforeWorld, beforeDisplay, beforeTiles
		legacyWords, legacyAddressableWords.floorStampPass_5ACD44 = beforeWords, beforeCounter
		floorTileDraw_5ACD3C, floorEdgeDraw_5ACD40, *shift = beforeTileDraw, beforeEdgeDraw, beforeShift
		Get_nox_client_texturedFloors_154956 = beforeTexturedFloors
		copy(table, beforeTable)
		*tileUsage, *edgeUsage = beforeTileUsage, beforeEdgeUsage
	})

	worldOwnerStorage.floorTileRows_85B7C0 = unsafe.Pointer(pointers)
	start := unsafe.Pointer(&buffer[0])
	SetFloorBufferStart_973CA0(start)
	SetFloorBufferEnd_973CD0(unsafe.Add(start, len(buffer)))
	*clientDisplayStorageNative = clientDisplayState{
		floorBufferPixelWidth_973CA4: stride / 2, floorBufferPixelHeight_973CAC: height, floorBufferByteStride_973CA8: stride, floorBufferCellColumns_973CB0: columns, floorBufferCellRows_973CB4: rows,
	}
	floorTileStorage.Count = 3
	for i, color := range []uint32{0x11111111, 0x58585858, 0xaaaaaaaa} {
		tile := &floorTileStorage.Definitions[i]
		tile.ImageReferences, tile.ImageIndexOffset, tile.SolidColor, tile.TextureFlags = unsafe.Pointer(handle), 0, color, 0
	}
	floorTileDraw_5ACD3C, floorEdgeDraw_5ACD40, *shift = SolidFloorTileDrawAddress_481770(), NoFloorEdgeDrawAddress_481BE0(), 1
	for row := range floorGridStep {
		width := 1 + 2*min(row, floorGridStep-1-row)
		x := floorGridStep/2 - min(row, floorGridStep-1-row)
		*memmap.PtrUint32(0x973CE0, 0x973DA0-0x973CE0+4*uintptr(row)) = uint32(x)
		*memmap.PtrUint32(0x973CE0, 0x973E60-0x973CE0+4*uintptr(row)) = uint32(width)
	}

	view := func(x, y int) *noxrender.Viewport {
		return &noxrender.Viewport{World: image.Rectangle{Min: image.Pt(x, y)}, Size: image.Pt(161, 151)}
	}
	BeginFloorFrame(view(195, 241))
	EndFloorFrame()
	for _, step := range []struct {
		name       string
		camera     image.Point
		dirty      bool
		origin     image.Point
		wrap       image.Point
		stationary bool
	}{
		{name: "at the edge", camera: image.Pt(242, 252), origin: image.Pt(173, 173), stationary: true},
		{name: "entering column then row", camera: image.Pt(243, 253), origin: image.Pt(219, 219), wrap: image.Pt(46, 46)},
		{name: "reverse both strips", camera: image.Pt(241, 241), origin: image.Pt(173, 173)},
		{name: "horizontal wrap borrows a row", camera: image.Pt(195, 241), origin: image.Pt(127, 173), wrap: image.Pt(230, 229)},
		{name: "horizontal wrap carries a row", camera: image.Pt(197, 241), origin: image.Pt(173, 173)},
		{name: "dirty redraw", camera: image.Pt(243, 253), dirty: true, origin: image.Pt(219, 173)},
	} {
		t.Run(step.name, func(t *testing.T) {
			initial := bytes.Clone(buffer)
			SetFloorBufferDirty_6F7A78(bool2int(step.dirty))
			BeginFloorFrame(view(step.camera.X, step.camera.Y))
			EndFloorFrame()
			origin := image.Pt(FloorBufferWorldX_973CB8(), FloorBufferWorldY_973CBC())
			wrap := image.Pt(FloorBufferWrapX_973CC8(), FloorBufferWrapY_973CCC())
			if origin != step.origin || wrap != step.wrap {
				t.Fatalf("camera %v: origin %v wrap %v, want %v and %v", step.camera, origin, wrap, step.origin, step.wrap)
			}
			if step.stationary && !bytes.Equal(initial, buffer) {
				t.Fatal("floor pixels changed before the camera reached an entering strip")
			}
		})
	}
	t.Run("signed horizontal viewport extent", func(t *testing.T) {
		backBufferWidth := Nox_getBackbufWidth
		t.Cleanup(func() { Nox_getBackbufWidth = backBufferWidth })
		Nox_getBackbufWidth = func() int { return 121 }
		oldColumn := legacyWords.floorBufferCellLeft_973CC0
		oldWrapX, oldWrapY := legacyWords.floorBufferWrapX_973CC8, legacyWords.floorBufferWrapY_973CCC
		oldStampPass := FloorStampPass_5ACD44()
		viewport := view(243, 253)
		scrollFloorColumn_481CE0(viewport, 0x7ffffff0)
		if legacyWords.floorBufferCellLeft_973CC0 != oldColumn || legacyWords.floorBufferWrapX_973CC8 != oldWrapX ||
			legacyWords.floorBufferWrapY_973CCC != oldWrapY || FloorStampPass_5ACD44() != oldStampPass {
			t.Fatal("overflowed right extent scrolled the floor cache")
		}
	})
	t.Run("different worlds at the same origin", func(t *testing.T) {
		first, second := new(server.Server), new(server.Server)
		for index, world := range []*server.Server{first, second} {
			world.Floor.Init()
			t.Cleanup(world.Floor.Free)
			world.FloorTiles.Count = 1
			world.FloorTiles.Definitions[0] = floorTileStorage.Definitions[index]
			world.FloorTiles.Definitions[0].TextureFlags = byte(index)
			for _, column := range world.Floor.Columns()[:16] {
				for row := range column[:16] {
					column[row].LayerFlags = 3
				}
			}
		}
		viewport := view(195, 241)
		if VisibleFloorRequiresTexturesInWorld_482570(viewport, first) != 0 ||
			VisibleFloorRequiresTexturesInWorld_482570(viewport, second) != 1 {
			t.Fatal("the texture requirement used another world's definition for tile 0")
		}
		second.FloorTiles.Definitions[0].TextureFlags = 0
		BeginFloorFrameInWorld(viewport, first, nil)
		EndFloorFrame()
		firstPixels := bytes.Clone(buffer)
		before := floorCache
		resources := floorRenderResourcesForWorld(second, nil)
		redrawFloorBuffer_4826A0(viewport, floorMapGridInWorld(second), &resources)
		secondPixels := bytes.Clone(buffer)
		if bytes.Equal(firstPixels, secondPixels) {
			t.Fatal("the two floor maps need different pixels")
		}
		copy(buffer, firstPixels)
		floorCache = before
		BeginFloorFrameInWorld(viewport, second, nil)
		EndFloorFrame()
		if !bytes.Equal(buffer, secondPixels) {
			t.Fatal("cached floor pixels from the first world survived the second draw")
		}
	})
}
