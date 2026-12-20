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
	flag        wall.Flags
	version     uint16
	countOffset uintptr // WORD counter in the original map loader.
}

const (
	mapWindowWallCountOffset_68956C     = 0x68956C - 0x5D4594 // GAME.EXE 0042933F, PE32 0x02933F.
	mapBreakableWallCountOffset_689570  = 0x689570 - 0x5D4594 // GAME.EXE 004295AE, PE32 0x0295AE.
	mapBreakableWallNextIDOffset_689574 = 0x689574 - 0x5D4594 // GAME.EXE 0042969D, PE32 0x02969D.
	mapSecretWallCountOffset_689578     = 0x689578 - 0x5D4594 // GAME.EXE 0042983D, PE32 0x02983D.
	mapSecretWallNextIDOffset_68957C    = 0x68957C - 0x5D4594 // GAME.EXE 00429989, PE32 0x029989.
)

var (
	mapWindowWalls    = mapTaggedWallSection{wall.FlagWindow, 2, mapWindowWallCountOffset_68956C}
	mapBreakableWalls = mapTaggedWallSection{wall.FlagBreakable, 1, mapBreakableWallCountOffset_689570}
	mapSecretWalls    = mapTaggedWallSection{wall.FlagSecret, 2, mapSecretWallCountOffset_689578}
)

func mapTaggedWallOffset(region *ntype.MapRegionCorners) ntype.Point32 {
	if region == nil {
		return ntype.Point32{}
	}
	bounds := MapRegionBoundsForCorners_428170(region)
	return ntype.Point32{
		X: bounds.Min.X/wall.GridStep - memmap.Int32(0x5D4594, mapWallOriginXOffset_689020),
		Y: bounds.Min.Y/wall.GridStep - memmap.Int32(0x5D4594, mapWallOriginYOffset_689024),
	}
}

func mapTaggedWallAt(pos ntype.Point32, temporary bool) *server.Wall {
	if temporary {
		if node := mapStagedWallAt5042F0(pos.X, pos.Y); node != nil {
			return node.wall
		}
		return nil
	}
	return GetServer().S().Walls.GetWallAtGrid(pos.Point())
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

func (record *mapTaggedWallRecord) transfer(cf *cryptfile.CryptFile, section mapTaggedWallSection, version int16) error {
	var pos [8]byte
	binary.LittleEndian.PutUint32(pos[0:4], uint32(record.position.X))
	binary.LittleEndian.PutUint32(pos[4:8], uint32(record.position.Y))
	if err := mapSectionTransfer(cf, pos[:]); err != nil {
		return err
	}
	record.position.X = int32(binary.LittleEndian.Uint32(pos[0:4]))
	record.position.Y = int32(binary.LittleEndian.Uint32(pos[4:8]))
	if section.flag == wall.FlagSecret {
		return record.secret.transfer(cf, version)
	}
	return nil
}

func (state *mapSecretWallState) transfer(cf *cryptfile.CryptFile, version int16) (err error) {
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

func (record *mapTaggedWallRecord) apply(w *server.Wall, section mapTaggedWallSection, version int16, temporary bool) error {
	switch section.flag {
	case wall.FlagWindow:
		w.WallFlags |= wall.FlagWindow
		if version < 2 {
			w.Variation = 0
		}
	case wall.FlagBreakable:
		w.WallFlags |= wall.FlagBreakable
		next := memmap.PtrUint32(0x5D4594, mapBreakableWallNextIDOffset_689574)
		w.ReplicationID = uint16(*next)
		*next++
		if !temporary {
			GetServer().S().Walls.AddBreakable(w)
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
		next := memmap.PtrUint32(0x5D4594, mapSecretWallNextIDOffset_68957C)
		w.AttachSecret(secret, uint16(*next))
		*next++
		if secret.State == 0 {
			if secret.Flags&server.SecretWallFlagDefaultOpen != 0 {
				secret.State, secret.SlideProgress, secret.OpenStateRecipientMask = server.SecretWallOpen, server.SecretWallFullyOpenProgress, ^uint32(0)
			} else {
				secret.State, secret.SlideProgress, secret.OpenStateRecipientMask = server.SecretWallClosed, 0, 0
			}
		}
		if !temporary {
			secretWallBlockNative410760(secret)
		}
	}
	return nil
}

func readMapTaggedWalls(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, section mapTaggedWallSection, version int16) error {
	encodedCount, err := cf.ReadU16()
	if err != nil {
		return err
	}
	*memmap.PtrUint16(0x5D4594, section.countOffset) = encodedCount
	// All three original sections enter the loop only for a positive signed WORD.
	count := int(int16(encodedCount))
	if count <= 0 {
		return nil
	}
	records := make([]mapTaggedWallRecord, count)
	offset := mapTaggedWallOffset(region)
	for i := range records {
		record := &records[i]
		if err := record.transfer(cf, section, version); err != nil {
			return err
		}
		record.position.X += offset.X
		record.position.Y += offset.Y
	}
	temporary := noxflags.HasGame(noxflags.GameMapGeneration)
	for _, record := range records {
		if w := mapTaggedWallAt(record.position, temporary); w != nil {
			if err := record.apply(w, section, version, temporary); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeMapTaggedWalls(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, section mapTaggedWallSection) error {
	var walls []*server.Wall
	GetServer().S().Walls.EachMapWall_410640(func(w *server.Wall) bool {
		if !w.WallFlags.Has(section.flag) {
			return true
		}
		if region != nil && !mapWallRegionContains_427F30(wall.GridStep*int32(w.GridX), wall.GridStep*int32(w.GridY), region) {
			return true
		}
		walls = append(walls, w)
		return true
	})
	for _, w := range walls {
		if section.flag == wall.FlagSecret && w.Secret() == nil {
			return fmt.Errorf("missing secret wall data at %v", w.GridPos())
		}
	}
	count := uint16(len(walls))
	*memmap.PtrUint16(0x5D4594, section.countOffset) = count
	if err := cf.WriteU16(count); err != nil {
		return err
	}
	for _, w := range walls {
		record := mapTaggedWallRecord{position: ntype.Point32{X: int32(w.GridX), Y: int32(w.GridY)}}
		if section.flag == wall.FlagSecret {
			secret := w.Secret()
			record.secret = mapSecretWallState{
				dwellSeconds:           secret.DwellSeconds,
				flags:                  secret.Flags,
				state:                  secret.State,
				slideProgress:          secret.SlideProgress,
				dwellFramesRemaining:   secret.DwellFramesRemaining,
				openStateRecipientMask: secret.OpenStateRecipientMask,
			}
		}
		if err := record.transfer(cf, section, int16(section.version)); err != nil {
			return err
		}
	}
	return nil
}

func mapRWTaggedWalls(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, section mapTaggedWallSection) error {
	if cf == nil {
		cf = cryptfile.Global()
		if cf == nil {
			return fmt.Errorf("wall map section requires an open crypt file")
		}
	}
	version, err := cf.ReadWriteU16(section.version)
	if err != nil {
		return err
	}
	if int16(version) > int16(section.version) {
		return fmt.Errorf("unsupported %s map section version %d", section.flag, version)
	}
	if cf.ReadOnly() {
		return readMapTaggedWalls(cf, region, section, int16(version))
	}
	return writeMapTaggedWalls(cf, region, section)
}

func Nox_server_mapRWSecretWalls_4297C0(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return mapRWTaggedWalls(cf, region, mapSecretWalls)
}

func Nox_server_mapRWDestructableWalls_429530(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return mapRWTaggedWalls(cf, region, mapBreakableWalls)
}

func Nox_server_mapRWWindowWalls_4292C0(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return mapRWTaggedWalls(cf, region, mapWindowWalls)
}
