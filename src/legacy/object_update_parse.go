package legacy

import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func objectUpdateParser[T any](parse func(*byte, *T)) server.ObjectParseFunc {
	return func(obj *server.ObjectType, args []string) error {
		text := append([]byte(strings.Join(args, " ")), 0)
		parse(&text[0], (*T)(obj.UpdateData))
		return nil
	}
}

func registerParsedObjectUpdate[T any](name string, address unsafe.Pointer, update server.UpdateFunc, parse func(*byte, *T)) {
	var record T
	server.RegisterObjectUpdateGo(name, address, update, unsafe.Sizeof(record))
	server.RegisterObjectUpdateParse(name, objectUpdateParser(parse))
}

func parseUpdateSkull(args *byte, data *server.SkullUpdateData) {
	if name, _ := scanThingWord(alloc.GoString(args)); name != "" {
		alloc.StrCopyZero(data.ProjectileName[:], name)
	}
	data.ProjectileType = 0
}

func parseUpdatePush(args *byte, data *server.PushUpdateData53B030) {
	if radius, rest, ok := legacycrt.ScanFloat32(alloc.GoString(args)); ok {
		data.Radius = radius
		if force, _, ok := legacycrt.ScanFloat32(rest); ok {
			data.Force = force
		}
	}
	data.RadiusCopy = data.Radius
}

func parseLoopAndDamageUpdateRecord(args *byte, record *server.LoopAndDamageUpdateData53B300) {
	parseUpdateLoopDamage(args, &record.Arguments)
}

func parseUpdateLoopDamage(args *byte, data *[3]int32) {
	for i := range data {
		value, next := scanThingIntNative(args)
		if next == nil {
			break
		}
		data[i], args = value, next
	}
}

func parseUpdateTrigger(args *byte, data *server.TriggerUpdateData) {
	tokens := legacyByteTokens{next: args}
	if name := tokens.take(" "); name != nil {
		data.SoundActivate = uint32(sound.ByLegacyName_40AF50(alloc.GoString(name)))
		if other := tokens.take(" "); other != nil {
			data.SoundDeactivate = uint32(sound.ByLegacyName_40AF50(alloc.GoString(other)))
		}
	}
}

func parseUpdateLifetime(args *byte, data *int32) {
	if value, next := scanThingIntNative(args); next != nil {
		*data = value
	}
}

func scanThingIntNative(args *byte) (int32, *byte) {
	value, span, _ := scanLegacyLongWidth(args, 10, legacyLongPrefixes{}, nativeLongBits)
	if span == 0 {
		return 0, nil
	}
	return int32(value), (*byte)(unsafe.Add(unsafe.Pointer(args), span))
}
