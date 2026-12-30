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

func (t mapPolygonTable) readVertices(cf *cryptfile.CryptFile, version int16, debug func(string, ...any)) error {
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
		if t.setVertex(index, remap, x, y) == nil {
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

func (t mapPolygonTable) bounds(vertices []uint32) ([4]int32, error) {
	var bounds [4]int32
	for i, index := range vertices {
		if index >= mapPolygonVertexCapacity {
			return bounds, fmt.Errorf("invalid map polygon vertex index %d", index)
		}
		angle := t.vertex(index)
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

func (t mapPolygonTable) readRecord(cf *cryptfile.CryptFile, version int16, index uint32, debug func(string, ...any), world *server.Server) (bool, error) {
	debug("[polygon] record=%d begin\n", index)
	poly, slot := t.newRecord()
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
	if err := t.readVertexIndices(cf, poly, slot); err != nil {
		return false, err
	}
	vertices := t.vertexIndices(poly, slot)
	debug("[polygon] record=%d vertices=%d ptr=%p\n", index, poly.VertexCount, unsafe.SliceData(vertices))
	poly.Bounds, err = t.bounds(vertices)
	if err != nil {
		return false, err
	}
	if version >= 2 {
		context := t.scriptNames(poly, slot)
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

func (t mapPolygonTable) readVertexIndices(cf *cryptfile.CryptFile, polygon *mapPolygonRecord, slot uint32) error {
	count := int(polygon.VertexCount)
	if t.state == nil {
		data, release := alloc.Calloc(count, 4)
		if data == nil {
			return fmt.Errorf("allocate map polygon vertices")
		}
		if err := mapSectionTransfer(cf, unsafe.Slice((*byte)(data), 4*count)); err != nil {
			release()
			return err
		}
		setMapPolygonVertices(unsafe.Pointer(polygon), (*uint32)(data))
		remapMapPolygonVertices_421040(unsafe.Pointer(polygon))
		return nil
	}
	wire := make([]byte, 4*count)
	if err := mapSectionTransfer(cf, wire); err != nil {
		return err
	}
	vertices := make([]uint32, count)
	remaps := t.state.Table.VertexRemaps
	for i := range vertices {
		index := binary.LittleEndian.Uint32(wire[4*i:])
		if remapped, ok := remaps[index]; ok {
			index = remapped
		}
		vertices[i] = index
	}
	t.state.Table.VertexIndices[slot] = vertices
	return nil
}

func (t mapPolygonTable) writeVertices(cf *cryptfile.CryptFile) error {
	var count uint32
	for angle := t.nextVertex(1); angle != nil; angle = t.nextVertex(angle.Index + 1) {
		count++
	}
	if err := cf.WriteU32(count); err != nil {
		return err
	}
	for angle := t.nextVertex(1); angle != nil; angle = t.nextVertex(angle.Index + 1) {
		if err := cf.WriteU32(angle.Index); err != nil {
			return err
		}
		var coords [8]byte
		binary.LittleEndian.PutUint32(coords[:4], math.Float32bits(angle.X))
		binary.LittleEndian.PutUint32(coords[4:], math.Float32bits(angle.Y))
		if err := mapSectionTransfer(cf, coords[:]); err != nil {
			return err
		}
	}
	return nil
}

func (t mapPolygonTable) writeRecord(cf *cryptfile.CryptFile, poly *mapPolygonRecord, slot uint32, world *server.Server) error {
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
	vertices := t.vertexIndices(poly, slot)
	if len(vertices) < int(poly.VertexCount) {
		return fmt.Errorf("map polygon has %d missing vertices", poly.VertexCount)
	}
	if err := t.writeVertexIndices(cf, vertices[:poly.VertexCount]); err != nil {
		return err
	}
	context := t.scriptNames(poly, slot)
	if err := mapPolygonHandlers(cf, poly, context, world); err != nil {
		return err
	}
	return cf.WriteU32(poly.Flags)
}

func (t mapPolygonTable) writeVertexIndices(cf *cryptfile.CryptFile, vertices []uint32) error {
	if t.state == nil {
		return mapSectionTransfer(cf, unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(vertices))), len(vertices)*4))
	}
	wire := make([]byte, 4*len(vertices))
	for i, index := range vertices {
		binary.LittleEndian.PutUint32(wire[4*i:], index)
	}
	return mapSectionTransfer(cf, wire)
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
	table := mapPolygonsInWorld(world)
	if cf.ReadOnly() {
		debug := func(string, ...any) {}
		if _, enabled := os.LookupEnv("NOX_DEBUG_POLYGONS"); enabled {
			debug = func(format string, args ...any) { fmt.Fprintf(os.Stderr, format, args...) }
		}
		if err := table.readVertices(cf, int16(version), debug); err != nil {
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
			quest, err := table.readRecord(cf, int16(version), i+1, debug, world)
			if err != nil {
				return fmt.Errorf("map polygon %d: %w", i+1, err)
			}
			if quest {
				questRegions++
			}
		}
		table.setQuestRegionCount(questRegions)
		return nil
	}

	if err := table.writeVertices(cf); err != nil {
		return err
	}
	var count uint32
	for polygon, _ := table.nextRecord(1); polygon != nil; polygon, _ = table.nextRecord(polygon.Index + 1) {
		count++
	}
	if err := cf.WriteU32(count); err != nil {
		return err
	}
	for polygon, slot := table.nextRecord(1); polygon != nil; polygon, slot = table.nextRecord(polygon.Index + 1) {
		if err := table.writeRecord(cf, polygon, slot, world); err != nil {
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
