package server

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/thingbin"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// ReadObjectTypeRecord reads a THNG definition after its tag at GAME.EXE
// 004E2CA7 (PE32 file offset 0x0E2CA7).
func (s *serverObjTypes) ReadObjectTypeRecord(file *binfile.MemFile) error {
	if len(file.Data()) == 0 {
		return io.ErrUnexpectedEOF
	}
	name, err := file.ReadString8()
	if err != nil {
		return fmt.Errorf("read object type name: %w", err)
	}
	name, _, _ = strings.Cut(name, "\x00")
	return s.addObjectType(name, func(typ *ObjectType) error {
		if err := typ.readTypeAttributes_4E3220(file); err != nil {
			return fmt.Errorf("read object type %q: %w", name, err)
		}
		return nil
	})
}

// readTypeAttributes_4E3220 runs the server THNG attributes in archive order.
// The dispatch table is at GAME.EXE 005B82B0 (PE32 file offset 0x1B82B0).
func (t *ObjectType) readTypeAttributes_4E3220(file *binfile.MemFile) error {
	for len(file.Data()) != 0 {
		line, err := file.ReadString8()
		if err != nil {
			return err
		}
		if line == "" {
			return nil
		}
		name, value := thingbin.SplitAttribute(line)
		if err := t.parseTypeAttribute(name, value, file); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return io.ErrUnexpectedEOF
}

func splitTypeCallbackToken(value string) (token, remaining string) {
	const delimiters = " \t\n\r"
	value = strings.TrimLeft(value, delimiters)
	if end := strings.IndexAny(value, delimiters); end >= 0 {
		return value[:end], value[end+1:]
	}
	return value, ""
}

// nextSpaceDelimitedArgument skips empty fields from splitting on spaces.
// Tabs within those fields belong to the token.
func nextSpaceDelimitedArgument(args []string) (string, []string) {
	for index, argument := range args {
		if argument != "" {
			return argument, args[index+1:]
		}
	}
	return "", nil
}

func (t *ObjectType) parseTypeAttribute(name, value string, file *binfile.MemFile) error {
	switch name {
	case "CLASS": // 00535B00.
		t.class, _ = thingbin.ParseMask(value, object.ParseClass)
	case "SUBCLASS": // 00535B30.
		t.subclass, _ = thingbin.ParseMask(value, object.ParseSubClass)
	case "FLAGS": // 00535AD0.
		t.flags, _ = thingbin.ParseMask(value, object.ParseFlag)
	case "MATERIAL": // 00535BE0.
		material, _ := thingbin.ParseMask(value, object.ParseMaterial)
		t.material = object.Material(uint16(material))
	case "EXTENT": // 00535990.
		extent, err := thingbin.ParseExtent(value)
		if err != nil {
			return err
		}
		return t.setExtent_535990(extent)
	case "ZSIZE": // 005359B0.
		bottom, top, ok := thingbin.ScanDimensionPair(value)
		if !ok {
			return errors.New("expected two Z bounds")
		}
		t.CollisionHeightMin = legacycrt.Float32TowardZero(float64(bottom))
		t.CollisionHeightMax = legacycrt.Float32TowardZero(float64(max(bottom, top)))
	case "MASS", "EXPERIENCE": // 00535B60 and 00535970.
		if number, _, ok := legacycrt.ScanFloat32(value); ok {
			if name == "MASS" {
				t.Mass = number
			} else {
				t.Experience = number
			}
		}
	case "CARRYCAPACITY", "HEALTH", "SPEED", "WEIGHT", "WORTH":
		if number, _, ok := legacycrt.ScanDecimalInt32(value); ok {
			switch name {
			case "CARRYCAPACITY": // 00535B80.
				t.CarryCap = int(uint16(number))
			case "HEALTH": // 00535A60.
				t.setHealth_535A60(uint16(number))
			case "SPEED": // 00535A20.
				t.setMovementSpeed_535A20(int(number))
			case "WEIGHT": // 00535BB0.
				t.Weight = byte(number)
			case "WORTH": // 00535A00.
				t.Worth = int(number)
			}
		}
	case "MENUICON", "PRETTYIMAGE": // 00535C30 and 00535C80.
		imageIndex, err := readTypeImageReference(file)
		if err != nil {
			return err
		}
		if name == "MENUICON" {
			t.Icon = int(imageIndex)
		}
	case "LIGHTINTENSITY": // 00535C20 returns success without a store.
	case "DRAW": // 00535CD0.
		reader := things.NewReader(file)
		draw, err := reader.ReadServerThingDraw()
		if buffered := reader.Buffered(); buffered != 0 {
			_, _ = file.Seek(-int64(buffered), io.SeekCurrent)
		}
		if err != nil {
			return err
		}
		return t.parseDraw_535CD0(draw)
	case "COLLIDE", "CREATE", "DAMAGE", "DAMAGESOUND", "DIE", "DROP", "INIT", "PICKUP", "UPDATE", "USE", "XFER":
		handler, argumentText := splitTypeCallbackToken(value)
		if handler == "" {
			return errors.New("missing callback name")
		}
		switch name {
		case "CREATE":
			t.parseCreateCallback_536830(handler)
			return nil
		case "DAMAGE":
			return t.parseDamage_536C60(handler)
		case "DAMAGESOUND":
			return t.parseDamageSound_536CF0(handler)
		case "DROP", "PICKUP":
			// The registered audio parsers read the next token using the
			// same delimiters as the handler name.
			callback := things.ProcFunc{Name: handler}
			if token, _ := splitTypeCallbackToken(argumentText); token != "" {
				callback.Args = []string{token}
			}
			if name == "DROP" {
				return t.parseDropCallback_536A20(&callback)
			}
			return t.parsePickupCallback_536710(&callback)
		case "XFER":
			return t.parseTransferCallback_5360A0(handler)
		}
		callback := things.ProcFunc{Name: handler}
		if argumentText != "" {
			// The native parsers rejoin these fields before applying their
			// own delimiter rules. Preserve the original argument bytes.
			callback.Args = strings.Split(argumentText, " ")
		}
		switch name {
		case "COLLIDE":
			return t.parseCollisionCallback_536EC0(&callback)
		case "DIE":
			return t.parseDeathCallback_536B80(&callback)
		case "INIT":
			return t.parseInitCallback_536930(&callback)
		case "UPDATE":
			return t.parseUpdateCallback_536620(&callback)
		case "USE":
			return t.parseUseCallback_5363F0(&callback)
		}
	}
	return nil
}

func readTypeImageReference(file *binfile.MemFile) (int32, error) {
	if len(file.Data()) < 4 {
		return 0, io.ErrUnexpectedEOF
	}
	index := file.ReadI32()
	if index == -1 {
		if len(file.Data()) < 2 {
			return 0, io.ErrUnexpectedEOF
		}
		file.Skip(1) // External image type.
		_, err := file.ReadString8()
		return index, err
	}
	return index, nil
}

// setExtent_535990 keeps the unused geometry from an earlier EXTENT record,
// as the 00423AD0 writes to the enclosing PE32 Shape at type +0x3C do.
func (t *ObjectType) setExtent_535990(extent things.Extent) error {
	switch extent := extent.(type) {
	case nil:
		t.Shape.Kind = ShapeKindNone
	case things.Center:
		t.Shape.Kind = ShapeKindCenter
	case things.Circle:
		t.Shape.Kind = ShapeKindCircle
		t.Shape.SetCircleRadius(extent.R)
	case things.Box:
		t.Shape.Kind = ShapeKindBox
		t.Shape.Box.Width = extent.W
		t.Shape.Box.Height = extent.H
		t.Shape.Box.Calc()
	default:
		return fmt.Errorf("unsupported shape type: %T", extent)
	}
	return nil
}

func (t *ObjectType) setHealth_535A60(health uint16) {
	if t.health != nil {
		alloc.Free(t.health)
	}
	t.health, _ = serverNativeNew(t.s.highAddresses, HealthData{})
	t.health.Cur, t.health.Max = health, health
}

func (t *ObjectType) setMovementSpeed_535A20(value int) {
	speed := legacycrt.Float32TowardZero(float64(value) / 32)
	t.MovementSpeedBonus = 0
	t.InitialMovementSpeed = speed
	t.BaseMovementSpeed = speed
}
