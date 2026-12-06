package legacy

import (
	"fmt"
	"io"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

func parseThingLightAngle(value string, limit int32) (uint16, bool) {
	degrees, _, ok := legacycrt.ScanDecimalInt32(value)
	if !ok || degrees < 0 || degrees >= limit {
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

func parseThingLightDirection_44B2D0(typ *client.ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	angle, ok := parseThingLightAngle(value, 360)
	if !ok {
		return fmt.Errorf("invalid light direction %q", value)
	}
	typ.LightDir = angle
	typ.LightDirectionMode = client.DrawableLightConeMode
	return nil
}

func parseThingLightPenumbra_44B330(typ *client.ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	angle, ok := parseThingLightAngle(value, 180)
	if !ok {
		return fmt.Errorf("invalid light penumbra %q", value)
	}
	typ.LightPenumbra = angle
	return nil
}

// thingClientUpdateToken returns the token and its end in the original input.
// The client update parser uses the whitespace at GAME.EXE 005B1EEC.
func thingClientUpdateToken(value string) (name string, end int) {
	const whitespace = " \t\n\r"
	name = strings.TrimLeft(value, whitespace)
	if split := strings.IndexAny(name, whitespace); split >= 0 {
		return name[:split], len(value) - len(name) + split
	}
	return name, len(value)
}

func parseThingClientUpdate_4B5C40(typ *client.ObjectType, _ *binfile.MemFile, value string, _ []byte) error {
	name, _ := thingClientUpdateToken(value)
	update := legacyThingClientUpdates[name]
	if update == nil {
		return fmt.Errorf("unknown client update %q", name)
	}
	typ.ClientUpdate = update
	return nil
}

func parseThingPrettyImage_44C500(typ *client.ObjectType, file *binfile.MemFile, _ string, _ []byte) error {
	if file == nil || len(file.Data()) < 4 {
		return io.ErrUnexpectedEOF
	}
	imageIndex := file.ReadI32()
	var externalType byte
	var externalName string
	if imageIndex == -1 {
		if len(file.Data()) < 2 {
			return io.ErrUnexpectedEOF
		}
		externalType = file.ReadU8()
		name, err := file.ReadString8()
		if err != nil {
			return err
		}
		externalName, _, _ = strings.Cut(name, "\x00")
	}
	handle := GetClient().R2().GetBag().ImageRef(int(imageIndex), externalType, externalName).C()
	typ.PrettyImage = uint32(uintptr(handle))
	return nil
}

func init() {
	client.RegisterThingParse("LIGHTDIRECTION", parseThingLightDirection_44B2D0)
	client.RegisterThingParse("LIGHTPENUMBRA", parseThingLightPenumbra_44B330)
	client.RegisterThingParse("CLIENTUPDATE", parseThingClientUpdate_4B5C40)
	client.RegisterThingParse("PRETTYIMAGE", parseThingPrettyImage_44C500)
}
