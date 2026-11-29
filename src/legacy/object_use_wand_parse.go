package legacy

import (
	"fmt"
	"strings"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func objectUseWandParser(parse func(func() string, *server.WandUseData) bool) server.ObjectParseFunc {
	return func(objt *server.ObjectType, args []string) error {
		text, _, _ := strings.Cut(strings.Join(args, " "), "\x00")
		next := func() string {
			word, rest, _ := strings.Cut(strings.TrimLeft(text, " "), " ")
			text = rest
			return word
		}
		if !parse(next, (*server.WandUseData)(objt.UseData.Ptr)) {
			return fmt.Errorf("cannot parse use data for %q", objt.ID())
		}
		return nil
	}
}

func parseWandCharges(next func() string, data *server.WandUseData) bool {
	token := next()
	if token == "" {
		return false
	}
	count, _ := server.ParseCRTDecimal32(token)
	data.Charge, data.MaxCharge = uint8(count), uint8(count)
	data.Progress = 100
	return true
}

func wandCooldown5361B0(token string) uint32 {
	return server.WandCooldownFrames5361B0(gameFPS(), legacycrt.Atof(token))
}

func parseWandCast5361B0(next func() string, data *server.WandUseData) bool {
	data.Kind = 1
	if !parseWandCharges(next, data) {
		return false
	}
	rate := next()
	if rate == "" {
		return false
	}
	data.Cooldown = wandCooldown5361B0(rate)
	name := next()
	if name == "" {
		return false
	}
	data.Spell = uint32(spell.ParseID(name))
	return true
}

func parseWandUse536260(next func() string, data *server.WandUseData) bool {
	data.Kind = 0
	if !parseWandCharges(next, data) {
		return false
	}
	name := next()
	if name == "" {
		return false
	}
	alloc.StrCopyZero(data.ProjectileName[:], name)
	data.ProjectileType = 0
	rate := next()
	if rate == "" {
		return false
	}
	data.Cooldown = wandCooldown5361B0(rate)
	flag := next()
	if flag == "MULTI_SHOT" {
		data.Flags |= 1
	}
	if name := next(); name != "" {
		data.Sound = uint32(sound.ByName(name))
	}
	return true
}
