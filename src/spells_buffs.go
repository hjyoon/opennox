package opennox

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

type spellBuffConf struct {
	Dur            int    // static duration for the spell
	DurOpt         string // load duration from this gamedata value
	DurOptMulQuest string // use this multiplier in Quest mode
	DurInSec       bool   // base duration is in seconds, not frames
	DurLevelMul    bool   // multiply base duration by spell level
	Once           bool   // only allow this buff to be cast once per target
	Defensive      bool
	Orig           *server.Object
	Offensive      bool
	PointFX        netmsg.Op // play this point effect at the target
}

func castBuffSpell(spellID spell.ID, enc server.EnchantID, lvl int, targ *server.Object, opts spellBuffConf) int {
	s := noxServer
	if targ == nil {
		return 0
	}
	if opts.Once && targ.HasEnchant(enc) {
		return 0
	}
	dur := opts.Dur
	if opts.DurOpt != "" {
		dur = int(legacycrt.TruncateSignedDWORD(s.Balance.Float32(opts.DurOpt)))
	}
	if opts.DurOptMulQuest != "" && noxflags.HasGame(noxflags.GameModeQuest) {
		// GAME.EXE 0052C572 multiplies the truncated base by a binary32
		// coefficient. The product is stored as binary32 before FISTP.
		multiplier := float64(s.Balance.Float32(opts.DurOptMulQuest))
		product := legacycrt.Mul53TowardZero(float64(dur), multiplier)
		dur = int(legacycrt.TruncateSignedDWORD(legacycrt.Float32TowardZero(product)))
	}
	if opts.DurInSec {
		dur *= int(s.TickRate())
	}
	if opts.DurLevelMul {
		dur *= lvl
	}
	if opts.Defensive {
		s.Spells.Dur.SpellDurationCancelOffensive4FF310(targ)
	}
	asObjectS(targ).ApplyEnchant(enc, dur, lvl)
	if opts.Orig != nil && opts.Offensive {
		recordPlayerAttribution_4E7540(opts.Orig, targ)
	}
	if opts.PointFX != 0 {
		s.SendPointFX_522FF0(opts.PointFX, targ.Pos())
	}
	return 1
}
