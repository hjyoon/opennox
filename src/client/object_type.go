package client

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/opennox/libs/log"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	thingsLog        = log.New("things")
	ThingDrawDefault unsafe.Pointer
)

type ThingFieldFunc func(typ *ObjectType, file *binfile.MemFile, value string, scratch []byte) error

type clientObjTypes struct {
	highAddresses          bool
	sm                     *strman.StringManager
	first                  *ObjectType
	byInd                  []*ObjectType
	byName                 map[string]*ObjectType
	duplicateNames         map[string]struct{}
	resolvedDuplicateNames atomic.Pointer[map[string]*ObjectType]
	localized              map[*ObjectType]objectTypeTextIDs
}

type objectTypeTextIDs struct {
	name, description strman.ID
}

func (c *clientObjTypes) SetLocalizedName(typ *ObjectType, name strman.ID) {
	ids := c.localized[typ]
	ids.name = name
	c.setTextIDs(typ, ids)
	typ.PrettyName = c.thingText(name)
}

func (c *clientObjTypes) SetLocalizedDescription(typ *ObjectType, description strman.ID) {
	ids := c.localized[typ]
	ids.description = description
	c.setTextIDs(typ, ids)
	typ.Desc = c.thingText(description)
}

func (c *clientObjTypes) setTextIDs(typ *ObjectType, ids objectTypeTextIDs) {
	if c.localized == nil {
		c.localized = make(map[*ObjectType]objectTypeTextIDs)
	}
	c.localized[typ] = ids
}

func (c *clientObjTypes) thingText(id strman.ID) *uint16 {
	return alloc.InternCString16(c.sm.GetStringInFile(id, "drawdb.c"))
}

func (c *clientObjTypes) RefreshLocalizedText() {
	for typ, ids := range c.localized {
		if ids.name != "" {
			typ.PrettyName = c.thingText(ids.name)
		}
		if ids.description != "" {
			typ.Desc = c.thingText(ids.description)
		}
	}
}

// Keep allocation policy outside the C-compatible ObjectType layout.
var highThingOwners sync.Map

func (t *ObjectType) UsesHighNativeMemory() bool {
	_, high := highThingOwners.Load(t)
	return high
}

func (c *clientObjTypes) init(sm *strman.StringManager) {
	c.sm = sm
}

func (c *clientObjTypes) TypesCnt() int {
	return len(c.byInd)
}

// TypeByInd reads the index assigned as the archive is loaded. GAME.EXE
// 0044CF10 uses the type table at 0069F224 and the count at 0069F228.
func (c *clientObjTypes) TypeByInd(index int) *ObjectType {
	if index < 1 || index >= len(c.byInd) {
		return nil
	}
	return c.byInd[index]
}

// IndByID returns the selected type index, as GAME.EXE 0044CFD0 does.
func (c *clientObjTypes) IndByID(id string) int {
	return c.TypeByID(id).Index()
}

// parseThingAttributes_44CE00 dispatches the counted attribute lines of a
// client THNG record. GAME.EXE PE32 file offset 0x04CE00.
func parseThingAttributes_44CE00(typ *ObjectType, file *binfile.MemFile, scratch []byte) {
	for {
		line, err := file.ReadString8()
		if err != nil {
			thingsLog.Println(err)
			return
		}
		if line == "" {
			return
		}
		name, value := splitThingAttribute_44CE35(line)
		if parse := clientThingParseFuncs[name]; parse != nil {
			if err := parse(typ, file, value, scratch); err != nil {
				thingsLog.Printf("%q (%d) %s: %v", typ.ID(), typ.Index(), name, err)
			}
		}
	}
}

// GAME.EXE 0044CE35 uses whitespace for the name, then 0044CE98 uses "="
// for the value. The copy beginning at 0044CEAB starts one byte into that
// token, past the separator space.
func splitThingAttribute_44CE35(line string) (name, value string) {
	line, _, _ = strings.Cut(line, "\x00")
	line = strings.TrimLeft(line, " \t\n\r")
	if end := strings.IndexAny(line, " \t\n\r"); end >= 0 {
		name = line[:end]
		remainder := strings.TrimLeft(line[end+1:], "=")
		if remainder != "" {
			token, _, _ := strings.Cut(remainder, "=")
			return name, token[1:]
		}
		return name, name
	}
	return line, line
}

// ReadType creates a client type from the THNG entry at GAME.EXE 0044C985.
// The type defaults are set at PE32 file offsets 0x04C9D6 through 0x04CA21.
func (c *clientObjTypes) ReadType(file *binfile.MemFile, scratch []byte) error {
	var typ *ObjectType
	if c.highAddresses {
		typ, _ = alloc.NewHigh(ObjectType{})
		highThingOwners.Store(typ, struct{}{})
	} else {
		typ, _ = alloc.New(ObjectType{})
	}
	id, err := file.ReadString8()
	if err != nil {
		highThingOwners.Delete(typ)
		alloc.Free(typ)
		return fmt.Errorf("cannot read object type: %w", err)
	}
	id, _, _ = strings.Cut(id, "\x00")
	if c.highAddresses {
		typ.Name = alloc.InternCStringHigh(id)
	} else {
		typ.Name = alloc.InternCString(id)
	}
	typ.MenuIcon = -1
	typ.TypeIndex = int32(len(c.byInd))
	c.byInd = append(c.byInd, typ)
	typ.ObjFlags |= object.FlagEnabled
	typ.LightFlags = lightColorSourceUnset
	typ.LightDirectionMode = DrawableLightRadialMode
	typ.AmbientLoopSoundID = 0
	typ.DrawFunc = ThingDrawDefault
	typ.ZSizeMin = 0
	typ.ZSizeMax = 30.0
	parseThingAttributes_44CE00(typ, file, scratch)
	typ.ObjNext = c.first
	c.first = typ
	c.indexTypeName(typ, id)
	// GAME.EXE 0044CB00 applies these fallback keys only to weighted types.
	if typ.Weight != 0 {
		if typ.PrettyName == nil {
			c.SetLocalizedName(typ, strman.ID("thing.db:"+id+"PrettyName"))
		}
		if typ.Desc == nil {
			c.SetLocalizedDescription(typ, strman.ID("thing.db:"+id+"Description"))
		}
	}
	return nil
}

func (c *clientObjTypes) Each(fnc func(it *ObjectType)) {
	var next *ObjectType
	for it := c.first; it != nil; it = next {
		next = it.ObjNext
		fnc(it)
	}
}

func (c *clientObjTypes) Nox_things_free_44C580_B() {
	clear(c.localized)
	c.Each(func(it *ObjectType) {
		highThingOwners.Delete(it)
		alloc.Free(it)
	})
	c.first = nil
	c.byInd = []*ObjectType{nil}
	c.byName = make(map[string]*ObjectType)
	c.duplicateNames = nil
	c.resolvedDuplicateNames.Store(nil)
}

type ObjectType struct {
	Name                  *byte           // PE32 +0x00. Interned archive identifier stored at 0044C9D4.
	PrettyName            *uint16         // PE32 +0x04. Localized display name stored at 0044C49D.
	Desc                  *uint16         // PE32 +0x08. Localized description stored at 0044C4CD.
	HalfWidth             uint8           // PE32 +0x0C. Half of the SIZE width, used as the drawable X anchor.
	HalfHeight            uint8           // PE32 +0x0D. Half of the SIZE height, used as the drawable Y anchor.
	Weight                uint8           // PE32 +0x0E. Item weight stored at 0044C462.
	LightFlags            uint8           // PE32 +0x0F. LIGHTCOLOR sets lightColorSourceExplicit at 0044B2B7.
	LightDirectionMode    uint32          // PE32 +0x10. Copied to drawable +0x0A8 by 0044D176.
	ShapeKind             uint16          // PE32 +0x14. GAME.EXE 0044D1A6 reads the low byte.
	SpriteZOffset         uint16          // PE32 +0x16. The thing's Z attribute, read at 0044D110 when creating a drawable.
	LightDir              uint16          // PE32 +0x18. LIGHTDIRECTION parser 0044B2D0.
	LightPenumbra         uint16          // PE32 +0x1A. LIGHTPENUMBRA parser 0044B330.
	TypeIndex             int32           // PE32 +0x1C. 0044C9E3 assigns the index into the type table referenced by 0069F224.
	ObjClass              object.Class    // PE32 +0x20. CLASS bit mask parsed at 0044B190.
	ObjSubClass           object.SubClass // PE32 +0x24. SUBCLASS bit mask parsed at 0044B1C0.
	ObjFlags              object.Flags    // PE32 +0x28. FLAGS bit mask parsed at 0044B160.
	LightIntensity        float32         // PE32 +0x2C. LIGHTINTENSITY parser 0044B230.
	LightColor            noxrender.RGB   // PE32 +0x30, +0x34, +0x38. LIGHTCOLOR parser 0044B250 writes the RGB integers.
	ReservedAfterLightRGB uint32          // PE32 +0x3C. The slot between the LIGHTCOLOR triplet and ShapeRadius, retained in the 0044C997 allocation.
	ShapeRadius           float32         // PE32 +0x40. GAME.EXE 0044D1AE reads the radius to initialize the drawable.
	ZSizeMin              float32         // PE32 +0x44. Lower ZSIZE bound stored at 0044C355.
	ZSizeMax              float32         // PE32 +0x48. Upper ZSIZE bound stored at 0044C35C.
	ShapeBoxWidth         float32         // PE32 +0x4C. Copied to drawable +0x38 at 0044D1C1.
	ShapeBoxHeight        float32         // PE32 +0x50. Copied to drawable +0x3C at 0044D1C7.
	DefaultXStatusFlags   uint32          // PE32 +0x54. The state animation parser sets bit 1 at 0044BE6A.
	DrawFunc              unsafe.Pointer  // PE32 +0x58. Draw callback stored at 0044C2D9.
	DrawData              unsafe.Pointer  // PE32 +0x5C. Draw data allocated by the registered parser.
	InitialAnimationFrame uint32          // PE32 +0x60. 0044D151 copies it to the drawable frame at +0x134.
	ClientUpdate          unsafe.Pointer  // PE32 +0x64. Client-side update callback stored at 004B5CC1.
	AmbientLoopSoundID    uint32          // PE32 +0x68. AUDIOLOOP parser 0044C401 stores the sound ID returned by 0040AF50.
	ObjNext               *ObjectType     // PE32 +0x6C. Link to the previous definition set at 0044CA38.
	PrettyImage           uint32          // PE32 +0x70. Image handle key stored at 0044C563.
	MenuIcon              int32           // PE32 +0x74. Menu icon bag index or -1, stored at 0044C3C6.
	LifetimeFrames        int32           // PE32 +0x78. LIFETIME parsed at 0044C410 and passed to the expiry scheduler at 0044D2A5.
	Health                uint16          // PE32 +0x7C. Initial drawable health stored at 0044C4F1.
	HealthPadding         uint16          // PE32 +0x7E. Completes the 0x80-byte type record after the health store at 0044C4F1.
}

func (t *ObjectType) C() unsafe.Pointer {
	return unsafe.Pointer(t)
}

func (t *ObjectType) ID() string {
	if t == nil || t.Name == nil {
		return ""
	}
	return alloc.GoString(t.Name)
}

func (t *ObjectType) Index() int {
	if t == nil {
		return 0
	}
	return int(t.TypeIndex)
}

func RegisterThingParse(name string, fnc ThingFieldFunc) {
	if _, ok := clientThingParseFuncs[name]; ok {
		panic("already registered")
	}
	clientThingParseFuncs[name] = fnc
}

var clientThingParseFuncs = map[string]ThingFieldFunc{
	"FLAGS":          parseThingFlags_44B160,
	"CLASS":          parseThingClass_44B190,
	"SUBCLASS":       parseThingSubclass_44B1C0,
	"EXTENT":         parseThingExtent_44B1F0,
	"LIGHTINTENSITY": parseThingLightIntensity_44B230,
	"LIGHTCOLOR":     parseThingLightColor_44B250,
	"Z":              parseThingSpriteZOffset_44C2F0,
	"ZSIZE":          parseThingZSize_44C320,
	"SIZE":           parseThingSize_44C370,
	"MENUICON":       parseThingMenuIcon_44C3B0,
	"AUDIOLOOP":      parseThingAmbientLoop_44C3F0,
	"LIFETIME":       parseThingLifetime_44C410,
	"WEIGHT":         parseThingWeight_44C440,
	"HEALTH":         parseThingHealth_44C4E0,
}

func parseThingFlags_44B160(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	var err error
	typ.ObjFlags, err = parseThingFlagList_423930(value, object.ParseFlag)
	return err
}

func parseThingClass_44B190(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	var err error
	typ.ObjClass, err = parseThingFlagList_423930(value, object.ParseClass)
	return err
}

func parseThingSubclass_44B1C0(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	var err error
	typ.ObjSubClass, err = parseThingFlagList_423930(value, object.ParseSubClass)
	return err
}

// GAME.EXE 00423930 and 00423A10 accept a leading NULL and split on "+"
// without removing spaces from the individual tokens.
func parseThingFlagList_423930[T ~uint32](value string, parse func(string) (T, error)) (mask T, lastError error) {
	if strings.HasPrefix(value, "NULL") {
		return 0, nil
	}
	for token := range strings.SplitSeq(value, "+") {
		bit, err := parse(token)
		if err != nil {
			lastError = err
		}
		mask |= bit
	}
	return mask, lastError
}

// GAME.EXE 0044B1FD delegates to the shape parser at 00423AD0. It compares
// fixed-width shape prefixes and scans the dimensions as PE32 floats.
func parseThingExtent_44B1F0(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	var kind server.ShapeKind
	var radius, width, height float32
	switch {
	case strings.HasPrefix(value, "NULL"):
		kind = server.ShapeKindNone
	case strings.HasPrefix(value, "CENTER"):
		kind = server.ShapeKindCenter
	case strings.HasPrefix(value, "CIRCLE"), strings.HasPrefix(value, "BOX"):
		dimensions := ""
		if end := strings.IndexAny(value, " \t\n\r\v\f"); end >= 0 {
			dimensions = value[end:]
		}
		first, rest, ok := legacycrt.ScanFloat32(dimensions)
		if !ok {
			return fmt.Errorf("missing shape dimension in %q", value)
		}
		if strings.HasPrefix(value, "CIRCLE") {
			kind, radius = server.ShapeKindCircle, first
		} else {
			second, _, ok := legacycrt.ScanFloat32(rest)
			if !ok {
				return fmt.Errorf("missing box height in %q", value)
			}
			kind, width, height = server.ShapeKindBox, first, second
		}
	default:
		return fmt.Errorf("unsupported extent %q", value)
	}
	typ.ShapeKind = uint16(kind)
	typ.ShapeRadius = radius
	typ.ShapeBoxWidth, typ.ShapeBoxHeight = width, height
	return nil
}

func parseThingLightIntensity_44B230(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	if intensity, _, ok := legacycrt.ScanFloat32(value); ok {
		typ.LightIntensity = intensity
	}
	return nil
}

func parseThingLightColor_44B250(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	// GAME.EXE 0044B274 requires all three channels. The clamp at 0044B284
	// limits only the upper bound.
	var channels [3]int
	for i := range channels {
		channel, rest, ok := legacycrt.ScanDecimalInt32(value)
		if !ok {
			return errors.New("expected RGB values")
		}
		channels[i] = int(min(channel, 255))
		value = rest
	}
	typ.LightFlags = lightColorSourceExplicit
	typ.LightColor = noxrender.RGB{R: channels[0], G: channels[1], B: channels[2]}
	return nil
}

func parseThingSpriteZOffset_44C2F0(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	offset, _, ok := legacycrt.ScanDecimalInt32(value)
	if !ok {
		return errors.New("expected a sprite Z offset")
	}
	typ.SpriteZOffset = uint16(offset)
	return nil
}

func scanThingDimensionPair(value string) (first, second int32, ok bool) {
	first, rest, ok := legacycrt.ScanDecimalInt32(value)
	if !ok {
		return 0, 0, false
	}
	second, _, ok = legacycrt.ScanDecimalInt32(rest)
	return first, second, ok
}

func parseThingZSize_44C320(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	lower, upper, ok := scanThingDimensionPair(value)
	if !ok {
		return errors.New("expected two Z bounds")
	}
	typ.ZSizeMin = float32(lower)
	typ.ZSizeMax = float32(max(lower, upper))
	return nil
}

func parseThingSize_44C370(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	width, height, ok := scanThingDimensionPair(value)
	if !ok {
		return errors.New("expected width and height")
	}
	typ.HalfWidth = uint8(width / 2)
	typ.HalfHeight = uint8(height / 2)
	return nil
}

func parseThingMenuIcon_44C3B0(typ *ObjectType, file *binfile.MemFile, _ string, _ []byte) error {
	typ.MenuIcon = file.ReadI32()
	if typ.MenuIcon == -1 {
		file.Skip(1) // External image type.
		file.SkipString8()
	}
	return nil
}

func parseThingAmbientLoop_44C3F0(typ *ObjectType, _ *binfile.MemFile, soundName string, _ []byte) error {
	typ.AmbientLoopSoundID = uint32(sound.ByName(soundName))
	return nil
}

func parseThingLifetime_44C410(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	lifetimeFrames, _, ok := legacycrt.ScanDecimalInt32(value)
	if !ok {
		return errors.New("expected a lifetime in frames")
	}
	typ.LifetimeFrames = lifetimeFrames
	return nil
}

func parseThingWeight_44C440(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	weight, _, ok := legacycrt.ScanDecimalInt32(value)
	if !ok {
		return errors.New("expected an item weight")
	}
	typ.Weight = uint8(weight)
	typ.ObjClass |= object.ClassPickup
	return nil
}

func parseThingHealth_44C4E0(typ *ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	// GAME.EXE calls atoi at 004023C2 and stores the result's low word.
	health, _ := server.ParseCRTDecimal32(value)
	typ.Health = uint16(health)
	return nil
}
