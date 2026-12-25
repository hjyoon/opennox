package legacy

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func readMapPolygonVertices(cf *cryptfile.CryptFile, version int16, debug func(string, ...any)) error {
	count, err := cf.ReadU32()
	if err != nil {
		return err
	}
	debug("[polygon] angles=%d version=%d\n", count, version)
	if count >= mapPolygonVertexCapacity {
		return fmt.Errorf("map has %d polygon vertices, maximum %d", count, mapPolygonVertexCapacity-1)
	}
	for index := uint32(1); index <= count; index++ {
		remap, err := cf.ReadU32()
		if err != nil {
			return err
		}
		var coords [8]byte
		if err := mapSectionTransfer(cf, coords[:]); err != nil {
			return err
		}
		x := math.Float32frombits(binary.LittleEndian.Uint32(coords[:4]))
		y := math.Float32frombits(binary.LittleEndian.Uint32(coords[4:]))
		if SetMapPolygonVertex_420D40(x, y, index, remap) == nil {
			return fmt.Errorf("initialize map polygon vertex %d", index)
		}
		if version < 3 {
			if _, err := cf.ReadU32(); err != nil {
				return err
			}
		}
	}
	return nil
}

func mapPolygonBounds(vertices []uint32) ([4]int32, error) {
	var bounds [4]int32
	for i, index := range vertices {
		if index >= mapPolygonVertexCapacity {
			return bounds, fmt.Errorf("invalid map polygon vertex index %d", index)
		}
		angle := MapPolygonVertex_421030(index)
		for axis, value := range [...]float32{angle.X, angle.Y} {
			if i == 0 {
				bounds[axis] = server.X87TruncateSignedDWORD419A70(value)
				bounds[axis+2] = bounds[axis]
				continue
			}
			v := float64(value)
			if v >= float64(bounds[axis]) {
				if v > float64(bounds[axis+2]) {
					bounds[axis+2] = server.X87TruncateSignedDWORD419A70(value)
				}
			} else {
				bounds[axis] = server.X87TruncateSignedDWORD419A70(value)
			}
		}
	}
	return bounds, nil
}

func mapPolygonHandlers(cf *cryptfile.CryptFile, poly *mapPolygonRecord, names *mapPolygonScriptNames, world *server.Server) error {
	deps := scriptHandlerXferRuntimeDeps4F5580(cf, world)
	var contextErr error
	storeContext := deps.storeContext
	deps.storeContext = func(dst *server.MapScriptCallbackName, name []byte) bool {
		if !storeContext(dst, name) {
			contextErr = fmt.Errorf("invalid map polygon script context for %d-byte name", len(name))
			return false
		}
		return true
	}
	for i := range poly.Handlers {
		var context *server.MapScriptCallbackName
		if names != nil {
			context = &names[i]
		}
		result := scriptHandlerXferNative4F5580(&poly.Handlers[i], context, deps)
		if contextErr != nil {
			return contextErr
		}
		if result == 0 {
			return fmt.Errorf("invalid map polygon script handler %d", i+1)
		}
	}
	return nil
}

func readMapPolygon(cf *cryptfile.CryptFile, version int16, index uint32, debug func(string, ...any), world *server.Server) (bool, error) {
	debug("[polygon] record=%d begin\n", index)
	poly := newMapPolygon()
	if poly == nil {
		return false, fmt.Errorf("initialize map polygon")
	}
	size, err := cf.ReadU8()
	if err != nil {
		return false, err
	}
	if int(size) >= len(poly.Name) {
		return false, fmt.Errorf("map polygon name is %d bytes, maximum %d", size, len(poly.Name)-1)
	}
	if err := mapSectionTransfer(cf, poly.Name[:size]); err != nil {
		return false, err
	}
	poly.Name[size] = 0
	if version < 3 {
		if _, err := cf.ReadU32(); err != nil {
			return false, err
		}
		var legacy [12]byte
		if err := mapSectionTransfer(cf, legacy[:]); err != nil {
			return false, err
		}
		poly.Color = [3]byte{legacy[0], legacy[4], legacy[8]}
	} else {
		for i := range poly.Color {
			if poly.Color[i], err = cf.ReadU8(); err != nil {
				return false, err
			}
		}
	}
	if poly.AudioZone, err = cf.ReadU8(); err != nil {
		return false, err
	}
	if poly.VertexCount, err = cf.ReadU16(); err != nil {
		return false, err
	}
	if poly.VertexCount == 0 {
		return false, fmt.Errorf("map polygon has no vertices")
	}
	sizeBytes := 4 * int(poly.VertexCount)
	vertexData, release := alloc.Calloc(int(poly.VertexCount), 4)
	if vertexData == nil {
		return false, fmt.Errorf("allocate map polygon vertices")
	}
	if err := mapSectionTransfer(cf, unsafe.Slice((*byte)(vertexData), sizeBytes)); err != nil {
		release()
		return false, err
	}
	setMapPolygonVertices(unsafe.Pointer(poly), (*uint32)(vertexData))
	remapMapPolygonVertices(unsafe.Pointer(poly))
	debug("[polygon] record=%d vertices=%d ptr=%p\n", index, poly.VertexCount, vertexData)
	poly.Bounds, err = mapPolygonBounds(unsafe.Slice((*uint32)(vertexData), poly.VertexCount))
	if err != nil {
		return false, err
	}
	if version >= 2 {
		context := mapPolygonScript(unsafe.Pointer(poly))
		debug("[polygon] record=%d handler1 data=%p\n", index, context)
		if err := mapPolygonHandlers(cf, poly, context, world); err != nil {
			return false, err
		}
		debug("[polygon] record=%d handlers done\n", index)
	}
	if version >= 4 {
		if poly.Flags, err = cf.ReadU32(); err != nil {
			return false, err
		}
		debug("[polygon] record=%d done\n", index)
	}
	return poly.Flags&MapPolygonSecretFlag != 0, nil
}

func writeMapPolygonVertices(cf *cryptfile.CryptFile) error {
	var count uint32
	for angle := nextMapPolygonVertex(1); angle != nil; angle = nextMapPolygonVertex(angle.Index + 1) {
		count++
	}
	if err := cf.WriteU32(count); err != nil {
		return err
	}
	for angle := nextMapPolygonVertex(1); angle != nil; angle = nextMapPolygonVertex(angle.Index + 1) {
		raw := unsafe.Slice((*byte)(unsafe.Pointer(angle)), 12)
		if err := mapSectionTransfer(cf, raw[:4]); err != nil {
			return err
		}
		if err := mapSectionTransfer(cf, raw[4:]); err != nil {
			return err
		}
	}
	return nil
}

func writeMapPolygon(cf *cryptfile.CryptFile, poly *mapPolygonRecord, world *server.Server) error {
	name := poly.Name[:alloc.StrLenS(poly.Name[:])]
	if err := cf.WriteU8(byte(len(name))); err != nil {
		return err
	}
	if err := mapSectionTransfer(cf, name); err != nil {
		return err
	}
	for _, color := range poly.Color {
		if err := cf.WriteU8(color); err != nil {
			return err
		}
	}
	if err := cf.WriteU8(poly.AudioZone); err != nil {
		return err
	}
	if err := cf.WriteU16(poly.VertexCount); err != nil {
		return err
	}
	vertexData := mapPolygonVertices(unsafe.Pointer(poly))
	if vertexData == nil && poly.VertexCount != 0 {
		return fmt.Errorf("map polygon has %d missing vertices", poly.VertexCount)
	}
	if err := mapSectionTransfer(cf, unsafe.Slice((*byte)(unsafe.Pointer(vertexData)), int(poly.VertexCount)*4)); err != nil {
		return err
	}
	context := mapPolygonScript(unsafe.Pointer(poly))
	if err := mapPolygonHandlers(cf, poly, context, world); err != nil {
		return err
	}
	return cf.WriteU32(poly.Flags)
}

func mapRWPolygons(cf *cryptfile.CryptFile, regionPresent bool, world *server.Server) error {
	if regionPresent {
		return nil
	}
	if cf == nil {
		cf = cryptfile.Global()
		if cf == nil {
			return fmt.Errorf("map polygons require an open crypt file")
		}
	}
	version, err := cf.ReadWriteU16(mapPolygonVersion)
	if err != nil {
		return err
	}
	if int16(version) > mapPolygonVersion {
		return fmt.Errorf("unsupported map polygon version %d", version)
	}
	if cf.ReadOnly() {
		debug := func(string, ...any) {}
		if _, enabled := os.LookupEnv("NOX_DEBUG_POLYGONS"); enabled {
			debug = func(format string, args ...any) { fmt.Fprintf(os.Stderr, format, args...) }
		}
		if err := readMapPolygonVertices(cf, int16(version), debug); err != nil {
			return err
		}
		count, err := cf.ReadU32()
		if err != nil {
			return err
		}
		debug("[polygon] records=%d\n", count)
		if count >= mapPolygonCapacity {
			return fmt.Errorf("map has %d polygons, maximum %d", count, mapPolygonCapacity-1)
		}
		var questRegions int32
		for i := range count {
			quest, err := readMapPolygon(cf, int16(version), i+1, debug, world)
			if err != nil {
				return fmt.Errorf("map polygon %d: %w", i+1, err)
			}
			if quest {
				questRegions++
			}
		}
		setQuestPolygonCount4D72D0(questRegions)
		return nil
	}

	if err := writeMapPolygonVertices(cf); err != nil {
		return err
	}
	var count uint32
	for p := FirstActiveMapPolygon_4210A0(); p != nil; p = NextActiveMapPolygon_4210E0(p) {
		count++
	}
	if err := cf.WriteU32(count); err != nil {
		return err
	}
	for p := FirstActiveMapPolygon_4210A0(); p != nil; p = NextActiveMapPolygon_4210E0(p) {
		if err := writeMapPolygon(cf, (*mapPolygonRecord)(unsafe.Pointer(p)), world); err != nil {
			return err
		}
	}
	return nil
}

func Nox_server_mapRWPolygons_428CD0(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return ReadWriteMapPolygonsInWorld_428CD0(cf, region, nil)
}

// ReadWriteMapPolygonsInWorld_428CD0 resolves polygon callbacks in the map's script VM.
func ReadWriteMapPolygonsInWorld_428CD0(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) error {
	return mapRWPolygons(cf, region != nil, world)
}
