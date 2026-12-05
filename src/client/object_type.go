package client

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"github.com/opennox/libs/log"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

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

type ThingFieldFunc func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error

type clientObjTypes struct {
	highAddresses bool
	sm            *strman.StringManager
	first         *ObjectType
	byInd         []*ObjectType
	byID          map[string]*ObjectType
	localized     map[*ObjectType]objectTypeTextIDs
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

func (c *clientObjTypes) TypeByID(id string) *ObjectType {
	return c.byID[strings.ToLower(id)]
}

func (c *clientObjTypes) TypeByInd(i int) *ObjectType {
	if i < 1 || i >= len(c.byInd) {
		return nil
	}
	return c.byInd[i]
}

func (c *clientObjTypes) IndByID(id string) int {
	return c.TypeByID(id).Index()
}

func (c *clientObjTypes) parseThing(f *binfile.MemFile, buf []byte, typ *ObjectType) error {
	for {
		line, err := f.ReadString8()
		if err == io.EOF {
			return nil
		} else if err != nil {
			thingsLog.Println(err)
			return nil
		}
		if len(line) == 0 {
			return nil
		}
		attr := firstWord(line)
		fnc := clientThingParseFuncs[attr]
		if fnc == nil {
			continue
		}
		val := ""
		if i := strings.IndexByte(line, '='); i >= 0 {
			val = strings.TrimSpace(line[i+1:])
		}
		if err = fnc(typ, f, val, buf); err != nil {
			thingsLog.Println(err)
		}
	}
}

func (c *clientObjTypes) ReadType(thg *binfile.MemFile, buf []byte) error {
	var typ *ObjectType
	if c.highAddresses {
		typ, _ = alloc.NewHigh(ObjectType{})
		highThingOwners.Store(typ, struct{}{})
	} else {
		typ, _ = alloc.New(ObjectType{})
	}
	id, err := thg.ReadString8()
	if err != nil {
		highThingOwners.Delete(typ)
		alloc.Free(typ)
		return fmt.Errorf("cannot read object type: %w", err)
	}
	if c.highAddresses {
		typ.Name = alloc.InternCStringHigh(id)
	} else {
		typ.Name = alloc.InternCString(id)
	}
	typ.MenuIcon = -1
	typ.TypeIndex = int32(len(c.byInd))
	c.byInd = append(c.byInd, typ)
	typ.ObjFlags |= 0x1000000
	typ.LightFlags = lightColorSourceUnset
	typ.LightDirectionMode = DrawableLightRadialMode
	typ.AmbientLoopSoundID = 0
	typ.DrawFunc = ThingDrawDefault
	typ.ZSizeMin = 0
	typ.ZSizeMax = 30.0
	if err := c.parseThing(thg, buf, typ); err != nil {
		delete(c.localized, typ)
		return fmt.Errorf("cannot parse object type %q: %w", id, err)
	}
	typ.ObjNext = c.first
	c.first = typ
	c.byID[strings.ToLower(id)] = typ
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
	c.byID = make(map[string]*ObjectType)
}

type ObjectType struct {
	Name                  *byte           // 0, 0x0
	PrettyName            *uint16         // 1, 0x4, 4
	Desc                  *uint16         // 2, 0x8, 8
	HalfWidth             uint8           // PE32 +0x0C. Half of the SIZE width, used as the drawable X anchor.
	HalfHeight            uint8           // PE32 +0x0D. Half of the SIZE height, used as the drawable Y anchor.
	Weight                uint8           // 3, 0xe, 14
	LightFlags            uint8           // PE32 +0x0F. LIGHTCOLOR sets lightColorSourceExplicit at 0044B2B7.
	LightDirectionMode    uint32          // PE32 +0x10. Copied to drawable +0x0A8 by 0044D176.
	ShapeKind             uint16          // PE32 +0x14. GAME.EXE 0044D1A6 reads the low byte.
	SpriteZOffset         uint16          // PE32 +0x16. The thing's Z attribute, read at 0044D110 when creating a drawable.
	LightDir              uint16          // PE32 +0x18. LIGHTDIRECTION parser 0044B2D0.
	LightPenumbra         uint16          // PE32 +0x1A. LIGHTPENUMBRA parser 0044B330.
	TypeIndex             int32           // PE32 +0x1C. 0044C9E3 assigns the index into the type table referenced by 0069F224.
	ObjClass              object.Class    // 8, 0x20, 32
	ObjSubClass           object.SubClass // 9, 0x24, 36
	ObjFlags              object.Flags    // 10, 0x28, 40
	LightIntensity        float32         // PE32 +0x2C. LIGHTINTENSITY parser 0044B230.
	LightColor            noxrender.RGB   // PE32 +0x30, +0x34, +0x38. LIGHTCOLOR parser 0044B250 writes the RGB integers.
	ReservedAfterLightRGB uint32          // PE32 +0x3C. The slot between the LIGHTCOLOR triplet and ShapeRadius, retained in the 0044C997 allocation.
	ShapeRadius           float32         // PE32 +0x40. GAME.EXE 0044D1AE reads the radius to initialize the drawable.
	ZSizeMin              float32         // 17, 0x44, 68
	ZSizeMax              float32         // 18, 0x48, 72
	ShapeBoxWidth         float32         // PE32 +0x4C. Copied to drawable +0x38 at 0044D1C1.
	ShapeBoxHeight        float32         // PE32 +0x50. Copied to drawable +0x3C at 0044D1C7.
	DefaultXStatusFlags   uint32          // PE32 offset 84. The state animation parser sets bit 1 at 0044BE6A.
	DrawFunc              unsafe.Pointer  // 22, 0x58, 88, same as nox_drawable->draw_func
	DrawData              unsafe.Pointer  // 23, 0x5c, 92
	InitialAnimationFrame uint32          // PE32 +0x60. 0044D151 copies it to the drawable frame at +0x134.
	ClientUpdate          unsafe.Pointer  // 25, 0x64, 100
	AmbientLoopSoundID    uint32          // PE32 +0x68. AUDIOLOOP parser 0044C401 stores the sound ID returned by 0040AF50.
	ObjNext               *ObjectType     // 27, 0x6c, 108
	PrettyImage           uint32          // 28, 0x70, 112
	MenuIcon              int32           // 29, 0x74, 116
	LifetimeFrames        int32           // PE32 +0x78. LIFETIME parsed at 0044C410 and passed to the expiry scheduler at 0044D2A5.
	Health                uint16          // 31, 0x7c, 124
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
	"CLASS": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		v, err := object.ParseClassSet(str)
		if err != nil {
			thingsLog.Printf("%q (%d): %v", typ.ID(), typ.Index(), err)
		}
		typ.ObjClass = v
		return nil
	},
	"SUBCLASS": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		v, err := object.ParseSubClassSet(str)
		if err != nil {
			thingsLog.Printf("%q (%d): %v", typ.ID(), typ.Index(), err)
		}
		typ.ObjSubClass = v
		return nil
	},
	"FLAGS": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		v, err := object.ParseFlagSet(str)
		if err != nil {
			thingsLog.Printf("%q (%d): %v", typ.ID(), typ.Index(), err)
		}
		typ.ObjFlags = v
		return nil
	},
	"EXTENT": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		extent, err := things.ParseExtent(str)
		if err != nil {
			return fmt.Errorf("cannot parse %q: %w", str, err)
		}
		typ.ShapeRadius = 0
		typ.ShapeBoxWidth = 0
		typ.ShapeBoxHeight = 0
		switch extent := extent.(type) {
		case nil:
			typ.ShapeKind = uint16(server.ShapeKindNone)
		case things.Center:
			typ.ShapeKind = uint16(server.ShapeKindCenter)
		case things.Circle:
			typ.ShapeKind = uint16(server.ShapeKindCircle)
			typ.ShapeRadius = extent.R
		case things.Box:
			typ.ShapeKind = uint16(server.ShapeKindBox)
			typ.ShapeBoxWidth = extent.W
			typ.ShapeBoxHeight = extent.H
		default:
			return fmt.Errorf("unsupported shape type: %T", extent)
		}
		return nil
	},
	"LIGHTINTENSITY": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		// GAME.EXE 0044B230 scans a binary32 value into the existing field.
		if value, _, ok := legacycrt.ScanFloat32(str); ok {
			typ.LightIntensity = value
		}
		return nil
	},
	"Z": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		offset, err := strconv.ParseInt(firstWord(str), 10, 32)
		if err != nil {
			return err
		}
		typ.SpriteZOffset = uint16(offset)
		return nil
	},
	"ZSIZE": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		sub := strings.SplitN(str, " ", 2)
		if len(sub) != 2 {
			return errors.New("expected two values")
		}
		min, err := strconv.Atoi(sub[0])
		if err != nil {
			return err
		}
		max, err := strconv.Atoi(sub[1])
		if err != nil {
			return err
		}
		if max < min {
			max = min
		}
		typ.ZSizeMin = float32(min)
		typ.ZSizeMax = float32(max)
		return nil
	},
	"SIZE": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		sub := strings.SplitN(str, " ", 2)
		if len(sub) != 2 {
			return errors.New("expected two values")
		}
		w, err := strconv.Atoi(sub[0])
		if err != nil {
			return err
		}
		h, err := strconv.Atoi(sub[1])
		if err != nil {
			return err
		}
		typ.HalfWidth = uint8(w / 2)
		typ.HalfHeight = uint8(h / 2)
		return nil
	},
	"MENUICON": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		typ.MenuIcon = f.ReadI32()
		if typ.MenuIcon == -1 {
			f.Skip(1)
			f.SkipString8()
		}
		return nil
	},
	"LIGHTCOLOR": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		// GAME.EXE 0044B250 scans three signed decimal fields before writing
		// the type. The clamp at 0044B284 only limits the upper bound.
		var channels [3]int
		for i := range channels {
			value, rest, ok := legacycrt.ScanDecimalInt32(str)
			if !ok {
				return errors.New("expected RGB values")
			}
			channels[i] = int(min(value, 255))
			str = rest
		}
		typ.LightFlags = lightColorSourceExplicit
		typ.LightColor = noxrender.RGB{R: channels[0], G: channels[1], B: channels[2]}
		return nil
	},
	"AUDIOLOOP": func(typ *ObjectType, _ *binfile.MemFile, soundName string, _ []byte) error {
		typ.AmbientLoopSoundID = uint32(sound.ByName(soundName))
		return nil
	},
	"LIFETIME": func(typ *ObjectType, _ *binfile.MemFile, attributeValue string, _ []byte) error {
		lifetimeFrames, err := strconv.ParseInt(firstWord(attributeValue), 10, 32)
		if err != nil {
			return err
		}
		typ.LifetimeFrames = int32(lifetimeFrames)
		return nil
	},
	"WEIGHT": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		v, err := strconv.ParseUint(firstWord(str), 10, 8)
		if err != nil {
			return err
		}
		typ.Weight = byte(v)
		typ.ObjClass |= object.ClassPickup
		return nil
	},
	"HEALTH": func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		v, err := strconv.ParseInt(firstWord(str), 10, 32)
		if err != nil {
			return err
		}
		typ.Health = uint16(v)
		return nil
	},
}
