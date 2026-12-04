package legacy

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func legacyThingAngle(value string, limit int64) (uint16, bool) {
	value = strings.TrimLeft(value, " \t\r\n\v\f")
	if value == "" {
		return 0, false
	}
	pos := 0
	if value[0] == '+' || value[0] == '-' {
		pos++
	}
	for pos < len(value) && value[pos] >= '0' && value[pos] <= '9' {
		pos++
	}
	degrees, err := strconv.ParseInt(value[:pos], 10, 64)
	if err != nil || degrees < 0 || degrees >= limit {
		return 0, false
	}
	turn := memmap.Float64(0x581450, 9560)
	scale := math.Float64frombits(uint64(legacyWords.fixedPointScaleBits_5839A0))
	bias := math.Float64frombits(uint64(legacyWords.doubleHalfBits_583998))
	return uint16(int64(float64(degrees)*turn*scale + bias)), true
}

var legacyThingClientUpdates = map[string]unsafe.Pointer{
	"ColorLightUpdateDraw":        drawableUpdateIDs.colorLight,
	"CloudUpdateDraw":             drawableUpdateIDs.cloud,
	"SmallCloudUpdateDraw":        drawableUpdateIDs.shortCloud,
	"DeathBallUpdateDraw":         drawableUpdateIDs.deathBall,
	"DeathBallFragmentUpdateDraw": drawableUpdateIDs.deathBallSmall,
	"DeathBallChargeUpdateDraw":   drawableUpdateIDs.deathBallCharge,
	"MagicUpdateDraw":             drawableUpdateIDs.magic,
	"SparkleTrailUpdateDraw":      drawableUpdateIDs.sparkleTrail,
	"MagicMissileUpdateDraw":      drawableUpdateIDs.magicMissile,
	"TeleportWakeUpdateDraw":      drawableUpdateIDs.teleportWake,
	"DrainManaUpdateDraw":         drawableUpdateIDs.drainMana,
	"HealUpdateDraw":              drawableUpdateIDs.heal,
	"CharmUpdateDraw":             drawableUpdateIDs.charm,
	"TitanFireballUpdateDraw":     drawableUpdateIDs.fireball,
	"StrongFireballUpdateDraw":    drawableUpdateIDs.fireballStrong,
	"FireballUpdateDraw":          drawableUpdateIDs.fireballMedium,
	"WeakFireballUpdateDraw":      drawableUpdateIDs.fireballWeak,
	"PitifulFireballUpdateDraw":   drawableUpdateIDs.fireballSmall,
	"FistUpdateDraw":              drawableUpdateIDs.fist,
	"MeteorUpdateDraw":            drawableUpdateIDs.meteor,
	"UndeadKillerClientUpdate":    drawableUpdateIDs.undeadKiller,
	"ManaBombChargeClientUpdate":  drawableUpdateIDs.manaBombCharge,
	"VortexSourceClientUpdate":    drawableUpdateIDs.vortex,
	"LinearOrbUpdateDraw":         drawableUpdateIDs.linearOrb,
	"MonsterGeneratorUpdateDraw":  drawableUpdateIDs.monsterGenerator,
}

func parseThingLightDirection(thing *client.ObjectType, _ *binfile.MemFile, attr *byte) bool {
	angle, ok := legacyThingAngle(alloc.GoString(attr), 360)
	if !ok {
		return false
	}
	thing.LightDir = angle
	thing.LightDirectionMode = 0
	return true
}

func parseThingLightPenumbra(thing *client.ObjectType, _ *binfile.MemFile, attr *byte) bool {
	angle, ok := legacyThingAngle(alloc.GoString(attr), 180)
	if !ok {
		return false
	}
	thing.LightPenumbra = angle
	return true
}

func parseThingClientUpdate(thing *client.ObjectType, _ *binfile.MemFile, attr *byte) bool {
	const delimiters = " \t\n\r"
	value := alloc.GoString(attr)
	name := strings.TrimLeft(value, delimiters)
	if end := strings.IndexAny(name, delimiters); end >= 0 {
		*(*byte)(unsafe.Add(unsafe.Pointer(attr), len(value)-len(name)+end)) = 0
		name = name[:end]
	}
	update := legacyThingClientUpdates[name]
	if update == nil {
		return false
	}
	thing.ClientUpdate = update
	return true
}

func parseThingPrettyImage(thing *client.ObjectType, f *binfile.MemFile, _ *byte) bool {
	var id int32
	if f != nil && len(f.Data()) >= 4 {
		id = f.ReadI32()
	}
	var kind byte
	var name [256]byte
	if id == -1 {
		kind = f.ReadU8()
		length := int(f.ReadU8())
		if n, _ := f.Read(name[:length]); n != length {
			return false
		}
	}
	ref := GetClient().R2().GetBag().ImageRef(int(id), kind, alloc.GoString(&name[0])).C()
	thing.PrettyImage = uint32(uintptr(unsafe.Pointer(ref)))
	return true
}

func init() {
	client.RegisterThingParse("LIGHTDIRECTION", wrapClientThingFunc(parseThingLightDirection))
	client.RegisterThingParse("LIGHTPENUMBRA", wrapClientThingFunc(parseThingLightPenumbra))
	client.RegisterThingParse("CLIENTUPDATE", wrapClientThingFunc(parseThingClientUpdate))
	client.RegisterThingParse("PRETTYIMAGE", wrapClientThingFunc(parseThingPrettyImage))
}

func wrapClientThingFunc(parse func(*client.ObjectType, *binfile.MemFile, *byte) bool) client.ThingFieldFunc {
	return func(typ *client.ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		StrNCopyBytes(buf, str)
		if !parse(typ, f, &buf[0]) {
			return fmt.Errorf("failed to parse %q", str)
		}
		return nil
	}
}
