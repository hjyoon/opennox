package legacy

import (
	"encoding/binary"
	"fmt"
	"unsafe"

	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapTaggedWallSection struct {
	flag    wall.Flags
	version uint16
}

type mapTaggedWallStream interface {
	mapSectionStream
	ReadU16() (uint16, error)
	WriteU16(uint16) error
	ReadWriteU8(uint8) (uint8, error)
	ReadWriteU16(uint16) (uint16, error)
	ReadWriteU32(uint32) (uint32, error)
}

const (
	mapTaggedWallCountersOffset_68956C  = 0x68956C - 0x5D4594
	mapBreakableWallNextIDOffset_689574 = 0x689574 - 0x5D4594
	mapSecretWallNextIDOffset_68957C    = 0x68957C - 0x5D4594
)

type mapTaggedWallCountersPE32 = ntype.MapTaggedWallCounters

var (
	_ [20]byte = [unsafe.Sizeof(mapTaggedWallCountersPE32{})]byte{}
	_ [0]byte  = [unsafe.Offsetof(mapTaggedWallCountersPE32{}.WindowCount)]byte{}
	_ [4]byte  = [unsafe.Offsetof(mapTaggedWallCountersPE32{}.BreakableCount)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mapTaggedWallCountersPE32{}.NextBreakableID)]byte{}
	_ [12]byte = [unsafe.Offsetof(mapTaggedWallCountersPE32{}.SecretCount)]byte{}
	_ [16]byte = [unsafe.Offsetof(mapTaggedWallCountersPE32{}.NextSecretID)]byte{}
)

var (
	mapWindowWalls    = mapTaggedWallSection{wall.FlagWindow, 2}
	mapBreakableWalls = mapTaggedWallSection{wall.FlagBreakable, 1}
	mapSecretWalls    = mapTaggedWallSection{wall.FlagSecret, 2}
)

func mapTaggedWallCounters_68956C() *mapTaggedWallCountersPE32 {
	return memmap.PtrT[mapTaggedWallCountersPE32](0x5D4594, mapTaggedWallCountersOffset_68956C)
}

func mapTaggedWallCountersInWorld_68956C(world *server.Server) *mapTaggedWallCountersPE32 {
	if usesSharedMapState(world) {
		return mapTaggedWallCounters_68956C()
	}
	return &world.Walls.MapTaggedCounters
}

func (section mapTaggedWallSection) countField(world *server.Server) *uint16 {
	counters := mapTaggedWallCountersInWorld_68956C(world)
	switch section.flag {
	case wall.FlagWindow:
		return &counters.WindowCount
	case wall.FlagBreakable:
		return &counters.BreakableCount
	case wall.FlagSecret:
		return &counters.SecretCount
	default:
		panic("invalid tagged wall section")
	}
}

func mapTaggedWallOffset(region *ntype.MapRegionCorners, world *server.Server, staged bool) ntype.Point32 {
	if region == nil {
		return ntype.Point32{}
	}
	var origin *mapWallGridOriginPE32
	if staged {
		origin = stagedMapSourceWallOriginInWorld(world)
	} else {
		origin = mapWallGridOriginInWorld_426A70(world)
	}
	bounds := MapRegionBoundsForCorners_428170(region)
	return ntype.Point32{
		X: bounds.Min.X/wall.GridStep - int32(origin.Column),
		Y: bounds.Min.Y/wall.GridStep - int32(origin.Row),
	}
}

func mapTaggedWallAt(world *server.Server, pos ntype.Point32, temporary bool) *server.Wall {
	if temporary {
		if node := mapStagedWallAtInWorld_5042F0(pos.X, pos.Y, world); node != nil {
			return node.Wall
		}
		return nil
	}
	return mapWallSectionWorld(world).Walls.GetWallAtGrid(pos.Point())
}

type mapTaggedWallRecord struct {
	position ntype.Point32
	secret   mapSecretWallState
}

// The serialized suffix starts after the 8-byte grid position. GAME.EXE
// 00429866–004298B0 (PE32 0x029866–0x0298B0) transfers these fields separately.
type mapSecretWallState struct {
	dwellSeconds           uint32 // File +0x08, runtime PE32 +0x10.
	flags                  byte   // File +0x0C, runtime PE32 +0x14.
	state                  byte   // File +0x0D, runtime PE32 +0x15, v2 onward.
	slideProgress          byte   // File +0x0E, runtime PE32 +0x16.
	dwellFramesRemaining   uint32 // File +0x0F, runtime PE32 +0x18.
	openStateRecipientMask uint32 // File +0x13, runtime PE32 +0x1C.
}

func (record *mapTaggedWallRecord) read(cf mapTaggedWallStream, section mapTaggedWallSection, version int16) error {
	if err := transferTaggedWallPosition(cf, &record.position); err != nil {
		return err
	}
	if section.flag == wall.FlagSecret {
		return record.secret.read(cf, version)
	}
	return nil
}

func transferTaggedWallPosition(cf mapSectionStream, position *ntype.Point32) error {
	var pos [8]byte
	binary.LittleEndian.PutUint32(pos[0:4], uint32(position.X))
	binary.LittleEndian.PutUint32(pos[4:8], uint32(position.Y))
	if err := mapSectionTransfer(cf, pos[:]); err != nil {
		return err
	}
	position.X = int32(binary.LittleEndian.Uint32(pos[0:4]))
	position.Y = int32(binary.LittleEndian.Uint32(pos[4:8]))
	return nil
}

func (state *mapSecretWallState) read(cf mapTaggedWallStream, version int16) (err error) {
	if state.dwellSeconds, err = cf.ReadWriteU32(state.dwellSeconds); err != nil {
		return err
	}
	if state.flags, err = cf.ReadWriteU8(state.flags); err != nil || version < 2 {
		return err
	}
	if state.state, err = cf.ReadWriteU8(state.state); err != nil {
		return err
	}
	if state.slideProgress, err = cf.ReadWriteU8(state.slideProgress); err != nil {
		return err
	}
	if state.dwellFramesRemaining, err = cf.ReadWriteU32(state.dwellFramesRemaining); err != nil {
		return err
	}
	state.openStateRecipientMask, err = cf.ReadWriteU32(state.openStateRecipientMask)
	return err
}

func (record *mapTaggedWallRecord) apply(w *server.Wall, section mapTaggedWallSection, version int16, temporary bool, world *server.Server) error {
	switch section.flag {
	case wall.FlagWindow:
		w.WallFlags |= wall.FlagWindow
		if version < 2 {
			w.Variation = 0
		}
	case wall.FlagBreakable:
		w.WallFlags |= wall.FlagBreakable
		counters := mapTaggedWallCountersInWorld_68956C(world)
		w.ReplicationID = uint16(counters.NextBreakableID)
		counters.NextBreakableID++
		if !temporary {
			mapWallSectionWorld(world).Walls.AddBreakable(w)
		}
	case wall.FlagSecret:
		p := alloc.CallocC(1, unsafe.Sizeof(server.SecretWall{}))
		if p == nil {
			return fmt.Errorf("allocate secret wall at %v", w.GridPos())
		}
		secret := (*server.SecretWall)(p)
		*secret = server.SecretWall{
			GridX:                  record.position.X,
			GridY:                  record.position.Y,
			Wall:                   w,
			DwellSeconds:           record.secret.dwellSeconds,
			Flags:                  record.secret.flags,
			State:                  record.secret.state,
			SlideProgress:          record.secret.slideProgress,
			DwellFramesRemaining:   record.secret.dwellFramesRemaining,
			OpenStateRecipientMask: record.secret.openStateRecipientMask,
		}
		counters := mapTaggedWallCountersInWorld_68956C(world)
		w.AttachSecret(secret, uint16(counters.NextSecretID))
		counters.NextSecretID++
		if secret.State == 0 {
			if secret.Flags&server.SecretWallFlagDefaultOpen != 0 {
				secret.State, secret.SlideProgress, secret.OpenStateRecipientMask = server.SecretWallOpen, server.SecretWallFullyOpenProgress, ^uint32(0)
			} else {
				secret.State, secret.SlideProgress, secret.OpenStateRecipientMask = server.SecretWallClosed, 0, 0
			}
		}
		if !temporary {
			if world == nil {
				secretWallBlockNative410760(secret)
			} else {
				world.Walls.AddSecret_410760(secret)
			}
		}
	}
	return nil
}

func readMapTaggedWalls(cf mapTaggedWallStream, region *ntype.MapRegionCorners, section mapTaggedWallSection, version int16, world *server.Server) error {
	encodedCount, err := cf.ReadU16()
	if err != nil {
		return err
	}
	countField := section.countField(world)
	*countField = encodedCount
	// All three original sections enter the loop only for a positive signed WORD.
	count := int(int16(encodedCount))
	if count <= 0 {
		return nil
	}
	type taggedWallPlacement struct {
		record    mapTaggedWallRecord
		target    *server.Wall
		temporary bool
	}
	placements := make([]taggedWallPlacement, 0, count)
	// Original 00429427, 004296BB and 004299D9 reload the count after each
	// record. Resolve its destination with the origin and mode at that point.
	for i := 0; i < int(int16(*countField)); i++ {
		var record mapTaggedWallRecord
		if err := record.read(cf, section, version); err != nil {
			return err
		}
		temporary := noxflags.HasGame(noxflags.GameMapGeneration)
		offset := mapTaggedWallOffset(region, world, temporary)
		record.position.X += offset.X
		record.position.Y += offset.Y
		if w := mapTaggedWallAt(world, record.position, temporary); w != nil {
			placements = append(placements, taggedWallPlacement{record: record, target: w, temporary: temporary})
		}
	}
	// Publish the state after reading the whole section so a truncated file
	// leaves both the walls and their replication lists intact.
	for i := range placements {
		p := &placements[i]
		if err := p.record.apply(p.target, section, version, p.temporary, world); err != nil {
			return err
		}
	}
	return nil
}

// GAME.EXE checks the optional region before the wall flag in the window
// (00429450, 004294B0), breakable (004296E0, 00429740), and secret (00429A00, 00429A60) callbacks.
func mapTaggedWallInSection(w *server.Wall, region *ntype.MapRegionCorners, section mapTaggedWallSection) bool {
	if region != nil && !mapWallRegionContains_427F30(wall.GridStep*int32(w.GridX), wall.GridStep*int32(w.GridY), region) {
		return false
	}
	return w.WallFlags.Has(section.flag)
}

func taggedWallSecretForWrite(w *server.Wall, section mapTaggedWallSection) (*server.SecretWall, error) {
	if section.flag != wall.FlagSecret {
		return nil, nil
	}
	secret := w.Secret()
	if secret == nil {
		return nil, fmt.Errorf("missing secret wall data at %v", w.GridPos())
	}
	return secret, nil
}

func writeMapTaggedWallRecord(cf mapTaggedWallStream, w *server.Wall, section mapTaggedWallSection) error {
	secret, err := taggedWallSecretForWrite(w, section)
	if err != nil {
		return err
	}
	position := ntype.Point32{X: int32(w.GridX), Y: int32(w.GridY)}
	if err := transferTaggedWallPosition(cf, &position); err != nil || secret == nil {
		return err
	}
	// GAME.EXE 00429ACC–00429B09 reads the attached state a field at a time.
	if _, err := cf.ReadWriteU32(secret.DwellSeconds); err != nil {
		return err
	}
	for _, field := range [...]*byte{&secret.Flags, &secret.State, &secret.SlideProgress} {
		if _, err := cf.ReadWriteU8(*field); err != nil {
			return err
		}
	}
	for _, field := range [...]*uint32{&secret.DwellFramesRemaining, &secret.OpenStateRecipientMask} {
		if _, err := cf.ReadWriteU32(*field); err != nil {
			return err
		}
	}
	return nil
}

func writeMapTaggedWalls(cf mapTaggedWallStream, region *ntype.MapRegionCorners, section mapTaggedWallSection, world *server.Server) error {
	walls := &mapWallSectionWorld(world).Walls
	count := section.countField(world)
	previousCount := *count
	*count = 0
	var writeErr error
	walls.EachMapWall_410640(func(w *server.Wall) bool {
		if !mapTaggedWallInSection(w, region, section) {
			return true
		}
		if _, writeErr = taggedWallSecretForWrite(w, section); writeErr != nil {
			return false
		}
		*count++
		return true
	})
	if writeErr != nil {
		*count = previousCount
		return writeErr
	}
	if err := cf.WriteU16(*count); err != nil {
		return err
	}
	// The original walks the current wall list again after transferring the count.
	walls.EachMapWall_410640(func(w *server.Wall) bool {
		if !mapTaggedWallInSection(w, region, section) {
			return true
		}
		writeErr = writeMapTaggedWallRecord(cf, w, section)
		return writeErr == nil
	})
	return writeErr
}

func mapRWTaggedWalls(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, section mapTaggedWallSection, world *server.Server) error {
	if cf == nil {
		cf = cryptfile.Global()
		if cf == nil {
			return fmt.Errorf("wall map section requires an open crypt file")
		}
	}
	return transferMapTaggedWalls(cf, region, section, world)
}

func transferMapTaggedWalls(cf mapTaggedWallStream, region *ntype.MapRegionCorners, section mapTaggedWallSection, world *server.Server) error {
	version, err := cf.ReadWriteU16(section.version)
	if err != nil {
		return err
	}
	if int16(version) > int16(section.version) {
		return fmt.Errorf("unsupported %s map section version %d", section.flag, version)
	}
	if cf.ReadOnly() {
		return readMapTaggedWalls(cf, region, section, int16(version), world)
	}
	return writeMapTaggedWalls(cf, region, section, world)
}

func ReadWriteMapSecretWalls_4297C0(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) error {
	return mapRWTaggedWalls(cf, region, mapSecretWalls, world)
}

func ReadWriteMapBreakableWalls_429530(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) error {
	return mapRWTaggedWalls(cf, region, mapBreakableWalls, world)
}

func ReadWriteMapWindowWalls_4292C0(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) error {
	return mapRWTaggedWalls(cf, region, mapWindowWalls, world)
}
