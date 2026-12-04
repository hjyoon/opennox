package opennox

import (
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
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	thingsLog                     = log.New("things")
	noxLoadedThings               *binfile.MemFile
	nox_images_arr1_787156        []*legacy.ImageRef
	mapObjectTypeCodes_6896C0     []uint16 // GAME.EXE stores the table length at 006896C4.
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

func nox_xxx_loadAllBinFiles_415470() error {
	if err := nox_xxx_parseSoundSetBin_424170("soundset.bin"); err != nil {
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
	if err := loadAllBinFileSections(thg, buf); err != nil {
		return err
	}
	return nil
}

func loadAllBinFileSections(thg *binfile.MemFile, buf []byte) error {
	s := noxServer
	s.Walls.ResetDefs()
	nativeAudioFX.resetDefs()
	legacy.LoadAllBinFileSectionsResetCounters()
	for {
		sect := thg.ReadU32()
		if sect == 0 {
			break
		}
		switch sect {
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
			if noxflags.HasGame(noxflags.GameFlag22) {
				legacy.Nox_thing_skip_AUD_414D40(thg)
			} else if err := nativeAudioFX.readAUD(thg); err != nil {
				return fmt.Errorf("failed to load audio: %w", err)
			}
		case 0x41564E54: // AVNT
			if noxflags.HasGame(noxflags.GameFlag22) {
				legacy.Nox_thing_skip_AVNT_452B00(thg)
			} else if err := nativeAudioFX.readAVNT(thg); err != nil {
				return fmt.Errorf("failed to load AVNT: %w", err)
			}
		case 0x57414C4C: // WALL
			if err := s.Walls.ReadWall(thg); err != nil {
				return err
			}
		case 0x464C4F52: // FLOR
			if legacy.Nox_thing_read_FLOR_411540(thg, buf) == 0 {
				return fmt.Errorf("failed to load floor")
			}
		case 0x45444745: // EDGE
			if legacy.Nox_thing_read_EDGE_411850(thg, buf) == 0 {
				return fmt.Errorf("failed to load edges")
			}
		case 0x4142494C: // ABIL
			if err := s.abilities.readAbilityDefinitions(thg); err != nil {
				return err
			}
		case 0x494D4147: // IMAG
			if err := nox_thing_read_IMAG_415700(thg); err != nil {
				return err
			}
			return nil
		}
	}
	return nil
}

func nox_thing_read_IMAG_415700(f *binfile.MemFile) error {
	cnt := int(f.ReadU32())
	nox_images_arr1_787156 = make([]*legacy.ImageRef, 0, cnt)
	for i := 0; i < cnt; i++ {
		if err := nox_thing_read_IMAG_one_42F660(f); err != nil {
			return fmt.Errorf("cannot read image %d: %w", i, err)
		}
	}
	return nil
}

func nox_thing_read_IMAG_one_42F660(f *binfile.MemFile) error {
	ref, _ := alloc.New(legacy.ImageRef{})
	nox_images_arr1_787156 = append(nox_images_arr1_787156, ref)

	name, _ := f.ReadString8()
	ref.SetName(name)

	kind := f.ReadI8()
	ref.RefKind = int8(kind)

	switch kind {
	case 1:
		ind := f.ReadI32()
		if ind == -1 {
			typ := f.ReadU8()
			name2, _ := f.ReadString8()
			if noxClient.r.Bag.LoadExternalImage(typ, name2) != nil {
				ref.SetName2(name2)
				ref.Field_25_0 = int8(typ)
			} else {
				ref.Field_25_0 = -1
			}
		}
		ref.Field_24 = unsafe.Pointer(uintptr(ind))
		return nil
	case 2:
		sz := f.ReadU8()
		arr, _ := alloc.Make([]noxrender.ImageHandle{}, sz)
		anim, _ := alloc.New(legacy.ImageRefAnim{})
		anim.OnEnd = nil
		anim.ImagesPtr = &arr[0]
		anim.ImagesSz = uint8(sz)
		anim.Field_2_1 = uint8(f.ReadU8())

		switch ityp, _ := f.ReadString8(); ityp {
		case "Loop":
			anim.AnimType = 2
		case "OneShot":
			anim.AnimType = 0
		default:
			return fmt.Errorf("unexpected anim type: %q", ityp)
		}
		for i := 0; i < len(arr); i++ {
			if ind := int(f.ReadI32()); ind == -1 {
				typ := f.ReadI8()
				name2, _ := f.ReadString8()
				arr[i] = noxClient.r.Bag.LoadExternalImage(byte(typ), name2).C()
			} else {
				arr[i] = noxClient.r.Bag.ImageByIndex(ind).C()
			}
		}
		ref.Field_24 = unsafe.Pointer(anim.C())
		return nil
	default:
		return fmt.Errorf("unsupported image kind: %d", int(kind))
	}
}

func (s *Server) nox_read_things_alternative_4E2B60() error {
	s.Server.FreeObjectTypes()
	buf, bfree := alloc.Make([]byte{}, 256*1024)
	defer bfree()
	thg, err := openThings()
	if err != nil {
		return err
	}
	for {
		sect := thg.ReadU32()
		if sect == 0 {
			break
		}
		switch sect {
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
			rd := things.NewReader(thg)
			th, err := rd.ReadThingSect()
			if n := rd.Buffered(); n != 0 {
				thg.Seek(-int64(n), io.SeekCurrent)
			}
			if err != nil {
				return err
			}
			if err = s.Types.ReadObjectType(th); err != nil {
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
	if noxflags.HasGame(noxflags.GameHost | noxflags.GameFlag22) {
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

func nox_xxx_parseThingBinClient_44C840_read_things() error {
	c := noxClient
	c.Nox_things_free_44C580()
	legacy.FreeFloorTileImages_485CF0()
	legacy.FreeFloorEdgeImages_485F30()
	c.Server.Walls.ResetSprites()

	thg, err := openThings()
	if err != nil {
		return err
	}

	buf, bfree := alloc.Make([]byte{}, 256*1024)
	defer bfree()

	for {
		sect := thg.ReadU32()
		if sect == 0 {
			break
		}
		switch sect {
		case 0x5350454C: // "SPEL"
			legacy.Nox_thing_skip_spells_415100(thg)
		case 0x4142494C: // "ABIL"
			legacy.Nox_thing_read_ability_415320(thg)
		case 0x41554420: // "AUD "
			legacy.Nox_thing_skip_AUD_414D40(thg)
		case 0x41564E54: // "AVNT"
			legacy.Nox_thing_skip_AVNT_452B00(thg)
		case 0x57414C4C: // "WALL"
			if err := c.ReadWalls(thg); err != nil {
				return err
			}
		case 0x464C4F52: // "FLOR"
			if legacy.ReadFloorTileImages_485B30(thg, buf) == 0 {
				return fmt.Errorf("nox_thing_read_floor_485B30 failed")
			}
		case 0x45444745: // "EDGE"
			if legacy.Nox_thing_read_edge_485D40(thg, buf) == 0 {
				return fmt.Errorf("nox_thing_read_edge_485D40 failed")
			}
		case 0x494D4147: // "IMAG"
			legacy.Nox_thing_read_image_415240(thg)
		case 0x54484E47: // "THNG"
			if err := c.Things.ReadType(thg, buf); err != nil {
				return err
			}
		}
	}
	c.Server.ReloadItems()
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
	for typeIndex, code := range mapObjectTypeCodes_6896C0 {
		if code == typeCode {
			return typeIndex
		}
	}
	return 0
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

func buildMapObjectTypeTOC_42BFE0() {
	s := noxServer
	if !noxflags.HasGame(noxflags.GameHost | noxflags.GameFlag22) {
		return
	}
	resetMapObjectTypeTOC_42BFB0()
	nextCode := uint16(1)
	registerType := func(typeIndex uint16) {
		if existingCode := mapObjectTypeCodes_6896C0[typeIndex]; existingCode == 0 {
			mapObjectTypeCodes_6896C0[typeIndex] = nextCode
			mapObjectTypeCodeCount_6896C8++
			nextCode++
		}
	}
	for obj := s.Objs.List; obj != nil; obj = obj.Next() {
		registerType(obj.TypeInd)
		for item := obj.FirstItem(); item != nil; item = item.NextItem() {
			registerType(item.TypeInd)
		}
		if obj.Class().Has(object.ClassMonsterGenerator) {
			registerGeneratorTemplateTypes_42C210(obj, registerType)
		}
	}
	for obj := s.Objs.Pending; obj != nil; obj = obj.Next() {
		registerType(obj.TypeInd)
		if obj.Class().Has(object.ClassMonsterGenerator) {
			registerGeneratorTemplateTypes_42C210(obj, registerType)
		}
	}
	for missile := s.Objs.MissileList; missile != nil; missile = missile.Next() {
		registerType(missile.TypeInd)
	}
	if !noxflags.HasGame(noxflags.GameFlag22) && noxflags.HasGame(noxflags.GameHost) &&
		noxflags.HasGame(noxflags.GameClient) && !noxflags.HasGame(noxflags.GameFlag23) {
		for drawable := noxClient.Objs.FirstDrawable_45A060(); drawable != nil; drawable = drawable.Next() {
			typeIndex := int(drawable.TypeIDVal)
			if objectTypeNeedsServerInstance_4E3AD0(typeIndex) == 0 && objectTypeHasIcon_4E3B80(typeIndex) {
				registerType(uint16(typeIndex))
			}
		}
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

func objectTypeNeedsServerInstance_4E3AD0(typeIndex int) int {
	if memmap.Uint32(0x5D4594, mapObjectPixieTypeOffset_752294) == 0 {
		*memmap.PtrUint32(0x5D4594, mapObjectPixieTypeOffset_752294) = uint32(noxServer.Types.PixieID())
	}
	definition := noxServer.Types.ByInd(typeIndex)
	if class := definition.Class(); !class.Has(object.ClassMissile) && class.Has(object.ClassImmobile) && !class.Has(object.ClassVisibleEnable) {
		if flags := definition.Flags(); flags.Has(object.FlagNoCollide) && !flags.Has(object.FlagShadow) {
			return 0
		}
	}
	return 1
}
