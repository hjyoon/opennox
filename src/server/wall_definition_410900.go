package server

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"unsafe"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/opennox/v1/internal/binfile"
)

// ReadWall loads a server definition and advances the wall table on success.
// GAME.EXE 00410900, PE32 file offset 0x010900.
func (walls *serverWalls) ReadWall(file *binfile.MemFile) error {
	return walls.readWallArchive(file, nil)
}

// ReadWallSprites_46A010 loads the sprites of an existing, case-sensitive wall
// definition. GAME.EXE PE32 file offset 0x06A010.
func (walls *serverWalls) ReadWallSprites_46A010(file *binfile.MemFile, resolveImage func(int, byte, string) unsafe.Pointer) error {
	if resolveImage == nil {
		return errors.New("missing wall sprite resolver")
	}
	return walls.readWallArchive(file, resolveImage)
}

func (walls *serverWalls) readWallArchive(file *binfile.MemFile, resolveImage func(int, byte, string) unsafe.Pointer) error {
	loadSprites := resolveImage != nil
	definitionIndex := walls.definitionCount_611C28
	if !loadSprites && definitionIndex >= len(walls.definitions_865C20) {
		return errors.New("too many wall definitions")
	}
	archiveOffset, ok := file.CheckedOffset()
	if !ok {
		return io.ErrUnexpectedEOF
	}
	reader := binenc.NewReader(file.Data())
	defer func() { file.Skip(reader.Offset()) }()

	if _, ok := reader.ReadU32(); !ok { // Each WALL tag is followed by an unused DWORD.
		return io.ErrUnexpectedEOF
	}
	name, ok := reader.ReadString8()
	if !ok {
		return io.ErrUnexpectedEOF
	}
	if loadSprites {
		definitionIndex = walls.DefIndByName(name)
		if definitionIndex < 0 {
			return fmt.Errorf("wall definition not found: %q", name)
		}
	}

	// A successful record preserves unvisited slots just as the PE32 readers
	// do. Publish the row only after the END marker has been checked.
	definition := walls.definitions_865C20[definitionIndex]
	var metadata *WallDef
	if !loadSprites {
		metadata = &definition
		// 0041096E copies 31 bytes with NUL padding and preserves byte 31.
		nameField := definition.NameBytes[:len(definition.NameBytes)-1]
		clear(nameField)
		copy(nameField, name)
	}
	if err := readWallArchiveMetadata(reader, archiveOffset, metadata); err != nil {
		return fmt.Errorf("wall %q: %w", name, err)
	}
	if err := readWallArchiveGraphics(reader, archiveOffset, &definition, resolveImage); err != nil {
		return fmt.Errorf("wall %q: %w", name, err)
	}
	end, ok := reader.ReadU32()
	if !ok {
		return io.ErrUnexpectedEOF
	}
	if end != 0x454E4420 { // "END "
		return fmt.Errorf("wall %q: expected section end", name)
	}
	walls.definitions_865C20[definitionIndex] = definition
	if !loadSprites {
		walls.definitionCount_611C28++
	}
	return nil
}

// readWallArchiveCount consumes the aligned PE32 item read by 0040AD60.
// WALL requests a single byte from each eight-byte block.
func readWallArchiveCount(reader *binenc.Reader, archiveOffset int) (int, error) {
	if !reader.Align(archiveOffset) {
		return 0, io.ErrUnexpectedEOF
	}
	block, ok := reader.ReadNext(8)
	if !ok {
		return 0, io.ErrUnexpectedEOF
	}
	return int(block[0]), nil
}

func readWallArchiveMetadata(reader *binenc.Reader, archiveOffset int, metadata *WallDef) error {
	settings, ok := reader.ReadNext(14)
	if !ok {
		return io.ErrUnexpectedEOF
	}
	brickCount, err := readWallArchiveCount(reader, archiveOffset)
	if err != nil {
		return err
	}
	var soundFields [3][]byte
	if metadata != nil {
		metadata.Flags = binary.LittleEndian.Uint32(settings[0:4])
		metadata.Material = binary.LittleEndian.Uint16(settings[4:6])
		metadata.ReservedMaterialWord = binary.LittleEndian.Uint16(settings[8:10])
		metadata.ReservedBeforeHealth = settings[12]
		metadata.Health = settings[13]
		metadata.BrickCount = byte(brickCount)
		clear(metadata.BrickNames[:])
		soundFields = [3][]byte{metadata.OpenSoundName[:], metadata.CloseSoundName[:], metadata.BreakSoundName[:]}
	}
	for brickIndex := range brickCount {
		if brickIndex >= len(WallDef{}.BrickNames) {
			return errors.New("too many wall brick names")
		}
		brickName, ok := reader.ReadString8()
		if !ok {
			return io.ErrUnexpectedEOF
		}
		if metadata != nil {
			copy(metadata.BrickNames[brickIndex][:], brickName)
		}
	}
	for _, soundField := range soundFields {
		soundName, ok := reader.ReadString8()
		if !ok {
			return io.ErrUnexpectedEOF
		}
		clear(soundField)
		copy(soundField, soundName)
	}
	variationPeriod, ok := reader.ReadU8()
	if !ok {
		return io.ErrUnexpectedEOF
	}
	if metadata != nil {
		metadata.VariationPeriod = variationPeriod
	}
	return nil
}

func readWallArchiveGraphics(reader *binenc.Reader, archiveOffset int, definition *WallDef, resolveImage func(int, byte, string) unsafe.Pointer) error {
	clear(definition.Sprites[:])
	variationLimit := len(definition.Sprites[0][0])
	if resolveImage != nil {
		variationLimit-- // 0046A209 rejects a client count of 16.
	}
	for direction := range wallDirectionNames_5A9E14 {
		variationCount, err := readWallArchiveCount(reader, archiveOffset)
		if err != nil {
			return err
		}
		if variationCount > variationLimit {
			return fmt.Errorf("too many sprite variations for %s: %d", WallDir(direction), variationCount)
		}
		if resolveImage == nil && variationCount != 0 {
			for spriteVariant := range definition.VariationCounts {
				definition.VariationCounts[spriteVariant][direction] = byte(variationCount)
			}
		}
		for variation := range variationCount {
			for spriteVariant := range definition.Sprites {
				drawOffset, ok := reader.ReadPointI32()
				if !ok {
					return io.ErrUnexpectedEOF
				}
				imageIndex, ok := reader.ReadI32()
				if !ok {
					return io.ErrUnexpectedEOF
				}
				var externalType byte
				var externalName string
				if imageIndex == -1 {
					externalType, ok = reader.ReadU8()
					if !ok {
						return io.ErrUnexpectedEOF
					}
					externalName, ok = reader.ReadString8()
					if !ok {
						return io.ErrUnexpectedEOF
					}
				}
				definition.DrawOffsets[spriteVariant][direction][variation] = drawOffset
				if resolveImage != nil {
					definition.Sprites[spriteVariant][direction][variation] = resolveImage(int(imageIndex), externalType, externalName)
				}
			}
		}
	}
	return nil
}
