package opennox

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"unsafe"

	"github.com/opennox/libs/log"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	thingsLog                     = log.New("things")
	noxLoadedThings               *binfile.MemFile
	imageResources_694868         legacy.ImageResourceTable
	mapObjectTypeCodes_6896C0     ntype.MapObjectTypeCodes // GAME.EXE stores the table length at 006896C4.
	mapObjectTypeCodeCount_6896C8 int
	dumpSpells                    = os.Getenv("NOX_DUMP_SPELLS") == "true"
)

func getThingName(i int) string {
	t := noxClient.Things.TypeByInd(i)
	if t == nil {
		return ""
	}
	return t.ID()
}

func openThings() (*binfile.MemFile, error) {
	thg := noxLoadedThings
	var err error
	if thg == nil {
		thg, err = binfile.LoadMemFile("thing.bin", crypt.ThingBin)
		if err != nil {
			return nil, fmt.Errorf("failed to open things: %w", err)
		}
		noxLoadedThings = thg
	}
	_, err = thg.Seek(0, io.SeekStart)
	return thg, err
}

func closeThings() {
	if noxLoadedThings == nil {
		return
	}
	noxLoadedThings.Free()
	noxLoadedThings = nil
}

// GAME.EXE VA 0x415470, PE32 file offset 0x015470.
func loadGameDataFiles_415470() error {
	if err := loadSoundSet_424170("soundset.bin"); err != nil {
		return err
	}
	buf, freeBuf := alloc.Make([]byte{}, 256*1024)
	defer freeBuf()
	if err := noxServer.Modif.LoadModifierDefinitions_412930("modifier.bin"); err != nil {
		return fmt.Errorf("failed to load modifiers: %w", err)
	}

	thg, err := openThings()
	if err != nil {
		return err
	}
	if err := loadGameDataSections_4154F8(thg, buf); err != nil {
		return err
	}
	return nil
}

// readThingSectionTag uses the item count returned by GAME.EXE 0040ACC0.
// A short read consumes the remaining bytes without dispatching a section.
func readThingSectionTag(file *binfile.MemFile) (uint32, bool) {
	var tag [4]byte
	count, _ := file.Read(tag[:])
	return binary.LittleEndian.Uint32(tag[:]), count == len(tag)
}

// GAME.EXE 004154F8 reads startup resources through the first IMAG section.
func loadGameDataSections_4154F8(thg *binfile.MemFile, buf []byte) error {
	s := noxServer
	s.Walls.ResetDefs()
	nativeAudioFX.resetDefs()
	legacy.ResetFloorDefinitionsInWorld_611C44(s.Server)
	legacy.ResetFloorEdgeDefinitionsInWorld_611C48(s.Server)
	for {
		sectionTag, ok := readThingSectionTag(thg)
		if !ok {
			break
		}
		switch sectionTag {
		case 0x5350454C: // SPEL
			if err := s.Spells.Read(thg, func(ref *things.ImageRef) unsafe.Pointer {
				if !noxflags.HasGame(noxflags.GameClient) {
					return nil
				}
				return unsafe.Pointer(noxClient.r.Bag.ThingsImageRef(ref))
			}, dumpSpells); err != nil {
				return err
			}
		case 0x41554420: // AUD
			if noxflags.HasGame(noxflags.GameMapEditor) {
				legacy.Nox_thing_skip_AUD_414D40(thg)
			} else if err := nativeAudioFX.readAUD(thg); err != nil {
				return fmt.Errorf("failed to load audio: %w", err)
			}
		case 0x41564E54: // AVNT
			if noxflags.HasGame(noxflags.GameMapEditor) {
				legacy.Nox_thing_skip_AVNT_452B00(thg)
			} else if err := nativeAudioFX.readAVNT(thg); err != nil {
				return fmt.Errorf("failed to load AVNT: %w", err)
			}
		case 0x57414C4C: // WALL
			if err := s.Walls.ReadWall(thg); err != nil {
				return err
			}
		case 0x464C4F52: // FLOR
			if legacy.ReadFloorDefinitionInWorld_411540(s.Server, thg, buf) == 0 {
				return fmt.Errorf("failed to load floor")
			}
		case 0x45444745: // EDGE
			if legacy.ReadFloorEdgeDefinitionInWorld_411850(s.Server, thg, buf) == 0 {
				return fmt.Errorf("failed to load edges")
			}
		case 0x4142494C: // ABIL
			if err := s.abilities.readAbilityDefinitions_415750(thg); err != nil {
				return err
			}
		case 0x494D4147: // IMAG
			if err := readImageResourceSection_415700(thg); err != nil {
				return err
			}
			return nil
		}
	}
	return nil
}

func readImageResourceSection_415700(file *binfile.MemFile) error {
	bag := noxClient.r.GetBag()
	resources, err := legacy.ReadImageResources_415700(file, func(imageIndex int, externalType byte, externalName string) noxrender.ImageHandle {
		if imageIndex == -1 {
			return bag.LoadExternalImage(externalType, externalName).C()
		}
		return bag.ImageByIndex(imageIndex).C()
	})
	if err != nil {
		return err
	}
	previous := imageResources_694868
	imageResources_694868 = resources
	previous.Free_42F526()
	return nil
}

// loadServerThings_4E2B60 rebuilds the server object types from the thing
// archive. GAME.EXE PE32 file offset 0xE2B60.
func (s *Server) loadServerThings_4E2B60() error {
	s.Server.FreeObjectTypes()
	buf, bfree := alloc.Make([]byte{}, 256*1024)
	defer bfree()
	thg, err := openThings()
	if err != nil {
		return err
	}
	for {
		sectionTag, ok := readThingSectionTag(thg)
		if !ok {
			break
		}
		switch sectionTag {
		case 0x5350454C: // SPEL
			legacy.Nox_thing_skip_spells_415100(thg)
		case 0x4142494C: // ABIL
			legacy.Nox_thing_read_ability_415320(thg)
		case 0x41554420: // AUD
			s.Audio.ReadAUD(thg)
		case 0x41564E54: // AVNT
			s.Audio.ReadAVNT(thg)
		case 0x57414C4C: // WALL
			if legacy.Nox_thing_read_WALL_414F60(thg, buf) == 0 {
				return fmt.Errorf("nox_thing_read_WALL_414F60 failed")
			}
		case 0x464C4F52: // FLOR
			if legacy.Nox_thing_read_FLOR_414DB0(thg) == 0 {
				return fmt.Errorf("nox_thing_read_FLOR_414DB0 failed")
			}
		case 0x45444745: // EDGE
			if legacy.Nox_thing_read_EDGE_414E70(thg, buf) == 0 {
				return fmt.Errorf("nox_thing_read_EDGE_414E70 failed")
			}
		case 0x494D4147: // IMAG
			legacy.Nox_thing_read_image_415240(thg)
		case 0x54484E47: // THNG
			if err := s.Types.ReadObjectTypeRecord(thg); err != nil {
				return err
			}
		}
	}
	if err := s.CheckTypes(); err != nil {
		return err
	}
	s.ReloadItems()
	s.RewardDefinitionsInit4F0640()
	allocateMapObjectTypeTOC_42BF10()
	return nil
}

func allocateMapObjectTypeTOC_42BF10() {
	client := noxClient
	if mapObjectTypeCodes_6896C0 != nil {
		return
	}
	var typeCount int
	if noxflags.HasGame(noxflags.GameHost | noxflags.GameMapEditor) {
		typeCount = client.srv.Types.Count()
	} else {
		if !noxflags.HasGame(noxflags.GameClient) {
			return
		}
		typeCount = client.Things.TypesCnt()
	}
	mapObjectTypeCodes_6896C0 = make([]uint16, typeCount)
	mapObjectTypeCodeCount_6896C8 = 0
}

// reloadClientThingResources_44C840 clears sprite resources and rebuilds them
// from the client sections of thing.bin. GAME.EXE PE32 file offset 0x04C840.
func reloadClientThingResources_44C840() error {
	client := noxClient
	client.Nox_things_free_44C580()
	legacy.FreeFloorTileImagesInWorld_485CF0(client.Server)
	legacy.FreeFloorEdgeImagesInWorld_485F30(client.Server)
	client.Server.Walls.ResetSprites()

	file, err := openThings()
	if err != nil {
		return err
	}

	scratch, freeScratch := alloc.Make([]byte{}, 256*1024)
	defer freeScratch()

	for {
		sectionTag, ok := readThingSectionTag(file)
		if !ok {
			break
		}
		switch sectionTag {
		case 0x5350454C: // "SPEL"
			legacy.Nox_thing_skip_spells_415100(file)
		case 0x4142494C: // "ABIL"
			legacy.Nox_thing_read_ability_415320(file)
		case 0x41554420: // "AUD "
			legacy.Nox_thing_skip_AUD_414D40(file)
		case 0x41564E54: // "AVNT"
			legacy.Nox_thing_skip_AVNT_452B00(file)
		case 0x57414C4C: // "WALL"
			if err := client.ReadWalls(file); err != nil {
				return err
			}
		case 0x464C4F52: // "FLOR"
			if legacy.ReadFloorTileImagesInWorld_485B30(client.Server, client.r.GetBag(), file, scratch) == 0 {
				return fmt.Errorf("nox_thing_read_floor_485B30 failed")
			}
		case 0x45444745: // "EDGE"
			if legacy.ReadFloorEdgeImagesInWorld_485D40(client.Server, client.r.GetBag(), file, scratch) == 0 {
				return fmt.Errorf("nox_thing_read_edge_485D40 failed")
			}
		case 0x494D4147: // "IMAG"
			legacy.Nox_thing_read_image_415240(file)
		case 0x54484E47: // "THNG"
			if err := client.Things.ReadType(file, scratch); err != nil {
				return err
			}
		}
	}
	client.Server.ReloadItems()
	allocateMapObjectTypeTOC_42BF10()
	return nil
}

func resetMapObjectTypeTOC_42BFB0() {
	mapObjectTypeCodes_6896C0 = make([]uint16, len(mapObjectTypeCodes_6896C0))
	mapObjectTypeCodeCount_6896C8 = 0
}

func freeMapObjectTypeTOC_42BF80() {
	mapObjectTypeCodes_6896C0 = nil
}

func mapObjectTypeIndexForCode_42C2B0(typeCode uint16) int {
	return mapObjectTypeCodes_6896C0.IndexForCode(typeCode)
}

func setMapObjectTypeCode_42C310(typeIndex int, typeCode uint16) {
	if mapObjectTypeCodes_6896C0 == nil {
		return
	}
	mapObjectTypeCodes_6896C0[typeIndex] = typeCode
}

func mapObjectTypeCode_42C2E0(typeIndex int) uint16 {
	if mapObjectTypeCodes_6896C0 == nil {
		return 0
	}
	return mapObjectTypeCodes_6896C0[typeIndex]
}

func mapObjectTypeCodeCount_42C300() uint16 {
	return uint16(mapObjectTypeCodeCount_6896C8)
}

func buildMapObjectTypeTOC_42BFE0(mapFile *cryptfile.CryptFile, world *server.Server) {
	if !noxflags.HasGame(noxflags.GameHost | noxflags.GameMapEditor) {
		return
	}
	world = mapSectionWorld(world)
	scopedTypeCodes := mapFile != nil && mapFile.MapObjectTypeCodes != nil
	var codes ntype.MapObjectTypeCodes
	if scopedTypeCodes {
		codes = make(ntype.MapObjectTypeCodes, world.Types.Count())
		mapFile.MapObjectTypeCodes = codes
	} else {
		resetMapObjectTypeTOC_42BFB0()
		codes = mapObjectTypeCodes_6896C0
	}
	nextCode := uint16(1)
	registered := 0
	registerType := func(typeIndex uint16) {
		if codes[typeIndex] == 0 {
			codes[typeIndex] = nextCode
			registered++
			nextCode++
		}
	}
	for obj := world.Objs.List; obj != nil; obj = obj.Next() {
		registerType(obj.TypeInd)
		for item := obj.FirstItem(); item != nil; item = item.NextItem() {
			registerType(item.TypeInd)
		}
		if obj.Class().Has(object.ClassMonsterGenerator) {
			registerGeneratorTemplateTypes_42C210(obj, registerType)
		}
	}
	for obj := world.Objs.Pending; obj != nil; obj = obj.Next() {
		registerType(obj.TypeInd)
		if obj.Class().Has(object.ClassMonsterGenerator) {
			registerGeneratorTemplateTypes_42C210(obj, registerType)
		}
	}
	for missile := world.Objs.MissileList; missile != nil; missile = missile.Next() {
		registerType(missile.TypeInd)
	}
	if !noxflags.HasGame(noxflags.GameMapEditor) && noxflags.HasGame(noxflags.GameHost) &&
		noxflags.HasGame(noxflags.GameClient) && !noxflags.HasGame(noxflags.GameMapGeneration) {
		if local := mapSaveClient(world); local != nil {
			for drawable := local.Objs.FirstDrawable_45A060(); drawable != nil; drawable = drawable.Next() {
				typeIndex := int(drawable.TypeIDVal)
				if objectTypeNeedsServerInstance_4E3AD0(world, typeIndex) == 0 && world.Types.HasMapIcon_4E3B80(typeIndex) {
					registerType(uint16(typeIndex))
				}
			}
		}
	}
	if scopedTypeCodes {
		mapFile.MapObjectTypeCodeCount = uint16(registered)
	} else {
		mapObjectTypeCodeCount_6896C8 = registered
	}
}

func registerGeneratorTemplateTypes_42C210(generator *server.Object, registerType func(typeIndex uint16)) {
	update := generator.UpdateDataMonsterGen()
	for i := 0; i < 3; i++ {
		for j := 0; j < 4; j++ {
			template := update.SpawnTemplates[4*i+j]
			if template != nil {
				registerType(template.TypeInd)
				for item := template.FirstItem(); item != nil; item = item.NextItem() {
					registerType(item.TypeInd)
				}
			}
		}
	}
}

const mapObjectPixieTypeOffset_752294 = 1563904

func objectTypeNeedsServerInstance_4E3AD0(world *server.Server, typeIndex int) int {
	if noxServer != nil && noxServer.Server == world && memmap.Uint32(0x5D4594, mapObjectPixieTypeOffset_752294) == 0 {
		*memmap.PtrUint32(0x5D4594, mapObjectPixieTypeOffset_752294) = uint32(world.Types.PixieID())
	}
	definition := world.Types.ByInd(typeIndex)
	if class := definition.Class(); !class.Has(object.ClassMissile) && class.Has(object.ClassImmobile) && !class.Has(object.ClassVisibleEnable) {
		if flags := definition.Flags(); flags.Has(object.FlagNoCollide) && !flags.Has(object.FlagShadow) {
			return 0
		}
	}
	return 1
}
