package legacy

import (
	"bytes"
	"encoding/binary"
	"io"
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const mapgenLoadMinimumRecord503830 = int32(56)

type mapgenLoadReader503830 struct {
	raw *binfile.File
	cf  *cryptfile.CryptFile
	end int64
}

func (r mapgenLoadReader503830) position() (int64, bool) {
	pos, err := r.raw.Seek(0, io.SeekCurrent)
	return pos, err == nil
}

func (r mapgenLoadReader503830) readRaw(dst []byte) bool {
	pos, ok := r.position()
	if !ok || pos > r.end || int64(len(dst)) > r.end-pos {
		return false
	}
	_, err := io.ReadFull(r.raw, dst)
	return err == nil
}

func (r mapgenLoadReader503830) readCrypt(dst []byte) bool {
	pos, ok := r.position()
	if !ok || pos > r.end || int64(len(dst)) > r.end-pos {
		return false
	}
	n, err := r.cf.ReadWrite(dst)
	return err == nil && n == len(dst)
}

func (r mapgenLoadReader503830) readRawU32() (uint32, bool) {
	var buf [4]byte
	if !r.readRaw(buf[:]) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(buf[:]), true
}

func (r mapgenLoadReader503830) readCryptU32() (uint32, bool) {
	var buf [4]byte
	if !r.readCrypt(buf[:]) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(buf[:]), true
}

func mapgenCString503830(buf []byte) string {
	if i := bytes.IndexByte(buf, 0); i >= 0 {
		buf = buf[:i]
	}
	return string(buf)
}

// mapgenLoadCurrent503830 restores the body of GAME.EXE 00503830 after the
// compatibility wrapper has selected and opened an AreaMap record. Parsing
// and all transient pointers stay native-width in Go; the legacy C symbol is
// retained only for callers that identify this routine by its original ABI.
func mapgenLoadCurrent503830() bool {
	return mapgenLoadCurrentInWorld_503830(cryptfile.Global(), nil)
}

func mapgenLoadCurrentInWorld_503830(cf *cryptfile.CryptFile, world *server.Server) bool {
	if cf == nil || cf.File == nil || cf.File.File == nil {
		return false
	}
	raw := cf.File.File

	var lengthBuf [4]byte
	if _, err := io.ReadFull(raw, lengthBuf[:]); err != nil {
		return false
	}
	recordLength := int32(binary.LittleEndian.Uint32(lengthBuf[:]))
	if recordLength < mapgenLoadMinimumRecord503830 {
		return false
	}
	afterLength, err := raw.Seek(0, io.SeekCurrent)
	if err != nil {
		return false
	}
	fileSize, err := raw.Size()
	if err != nil || afterLength > fileSize || int64(recordLength) > fileSize-afterLength {
		return false
	}
	reader := mapgenLoadReader503830{raw: raw, cf: cf, end: afterLength + int64(recordLength)}

	var one [1]byte
	if !reader.readRaw(one[:]) || one[0] >= 64 {
		return false
	}
	name := make([]byte, int(one[0]))
	if !reader.readRaw(name) || !reader.readRaw(one[:]) {
		return false
	}
	if !reader.readRaw(one[:]) {
		return false
	}
	version := one[0]
	var ignored [8]byte
	if !reader.readRaw(ignored[:]) {
		return false
	}
	if version > 1 {
		attachmentLength, ok := reader.readRawU32()
		if !ok || int32(attachmentLength) < 0 {
			return false
		}
		pos, ok := reader.position()
		if !ok || pos > reader.end || int64(attachmentLength) > reader.end-pos {
			return false
		}
		if _, err := raw.Seek(int64(attachmentLength), io.SeekCurrent); err != nil {
			return false
		}
	}

	magic, ok := reader.readRawU32()
	if !ok || magic != mapgenMagic502ED0 {
		return false
	}
	wallX, ok := reader.readRawU32()
	if !ok {
		return false
	}
	wallY, ok := reader.readRawU32()
	if !ok {
		return false
	}
	if world != nil {
		// Legacy transfers can read the shared origin during a prefab load.
		previousOrigin := *mapWallGridOrigin_426A70()
		defer setMapWallOrigin_426A80(&previousOrigin)
		origin := ntype.MapWallGridOrigin{Column: wallX, Row: wallY}
		// Some section transfers use the normal map origin when generation is disabled.
		previousWorldOrigin := world.Map.WallOrigin
		defer func() { world.Map.WallOrigin = previousWorldOrigin }()
		world.Map.WallOrigin = origin
		world.MapgenStaging.SourceWallOrigin = origin
		world.MapgenStaging.HasSourceOrigin = true
	}
	SetMapWallOrigin_426A80(wallX, wallY)

	var corners ntype.MapRegionCorners
	// The AreaMap record lists north, south, west and east in that order.
	for _, corner := range [...]*ntype.Point32{&corners.North, &corners.South, &corners.West, &corners.East} {
		x, ok := reader.readRawU32()
		if !ok {
			return false
		}
		y, ok := reader.readRawU32()
		if !ok {
			return false
		}
		*corner = ntype.Point32{X: int32(x), Y: int32(y)}
	}
	orderMapRegionCorners_4D3C80(&corners)
	*stagedMapBoundsInWorld(world) = corners
	bounds := MapRegionBoundsForCorners_428170(&corners)

	cf.SetXOR(true)
	for {
		if !reader.readCrypt(one[:]) {
			return false
		}
		if one[0] == 0 {
			cf.SetXOR(false)
			return true
		}
		sectionName := make([]byte, int(one[0]))
		if !reader.readCrypt(sectionName) {
			return false
		}
		sectionLength, ok := reader.readCryptU32()
		if !ok {
			return false
		}
		sectionStart, ok := reader.position()
		if !ok || sectionStart > reader.end || int64(sectionLength) > reader.end-sectionStart {
			return false
		}

		name := mapgenCString503830(sectionName)
		var handled bool
		var err error
		if world != nil {
			if ReadPrefabMapSectionInWorld_426EA0 == nil {
				return false
			}
			handled, err = ReadPrefabMapSectionInWorld_426EA0(cf, world, &corners, name)
		} else {
			if ReadMapSection_426EA0 == nil {
				return false
			}
			handled, err = ReadMapSection_426EA0(&corners, name)
		}
		if err != nil {
			mapLog.Println(err)
			return false
		}
		if !handled {
			var placed bool
			if world == nil {
				placed = mapgenLoadPlaceObject503830(name, &bounds)
			} else {
				placed = mapgenLoadPlaceObjectInWorld_503830(cf, name, &bounds, world)
			}
			if !placed {
				return false
			}
		}

		pos, ok := reader.position()
		if !ok || pos > sectionStart+int64(sectionLength) {
			return false
		}
	}
}

// The transfer and placement steps share the same map region bounds.
type mapgenLoadObjectDeps503830 struct {
	newObject   func(string) *server.Object
	xfer        func(*server.Object, *ntype.MapRegionBounds) error
	freeObject  func(*server.Object)
	placeObject func(*server.Object, *ntype.Point32) int32
}

func mapgenLoadObjectWithDeps503830(name string, bounds *ntype.MapRegionBounds, deps mapgenLoadObjectDeps503830) bool {
	obj := deps.newObject(name)
	if obj == nil {
		return false
	}
	if obj.Xfer == nil || deps.xfer(obj, bounds) != nil {
		deps.freeObject(obj)
		return false
	}
	// GAME.EXE ignores the placement result. Placement owns the object,
	// including its cleanup on rejection.
	var origin *ntype.Point32
	if bounds != nil {
		origin = &bounds.Min
	}
	deps.placeObject(obj, origin)
	return true
}

var mapgenLoadPlaceObject503830 = func(name string, bounds *ntype.MapRegionBounds) bool {
	return mapgenLoadPlaceObjectInWorld_503830(cryptfile.Global(), name, bounds, nil)
}

func mapgenLoadPlaceObjectInWorld_503830(file *cryptfile.CryptFile, name string, bounds *ntype.MapRegionBounds, world *server.Server) bool {
	s := mapgenServerInWorld(world)
	return mapgenLoadObjectWithDeps503830(name, bounds, mapgenLoadObjectDeps503830{
		newObject: s.NewObjectByTypeID,
		xfer: func(obj *server.Object, bounds *ntype.MapRegionBounds) error {
			return obj.CallXferOnFile(file, unsafe.Pointer(bounds))
		},
		freeObject: func(obj *server.Object) {
			s.Objs.FreeObject(obj)
		},
		placeObject: func(obj *server.Object, origin *ntype.Point32) int32 {
			return PlaceLoadedMapObjectInWorld_4F3F50(obj, nil, origin, world)
		},
	})
}
