package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

type spellMissiles struct {
	server                *Server
	projectileTypeBySpell map[spell.ID]int // GAME.EXE 00540191 caches the MagicMissile type at 008340C4.
}

func (sp *spellMissiles) Init(gameServer *Server) {
	sp.server = gameServer
	sp.projectileTypeBySpell = make(map[spell.ID]int)
}

func (sp *spellMissiles) Free() {
	sp.projectileTypeBySpell = nil
}

func (sp *spellMissiles) castSpellMissiles_540160(spellID spell.ID, _, owner, caster *server.Object, _ *server.SpellAcceptArg, level int) int {
	spellDef := sp.server.Spells.DefByInd(spellID)
	options := spellDef.Def.Missiles.Level(level)
	projectileType, ok := sp.projectileTypeBySpell[spellID]
	if !ok {
		projectileType = sp.server.Types.IndByID(options.Projectile)
		sp.projectileTypeBySpell[spellID] = projectileType
	}
	activeCount := int(owner.CountSubOfType(int32(projectileType)))
	var spawnCount, maxActiveCount int
	if options.Count <= 0 {
		// GAME.EXE 005401A3 and 005401D1 each fetch MagicMissileCount.
		spawnCount = int(sp.server.Balance.FloatInd("MagicMissileCount", level-1))
		maxActiveCount = int(sp.server.Balance.FloatInd("MagicMissileCount", level-1))
	} else {
		spawnCount, maxActiveCount = options.Count, options.Count
	}
	if activeCount+spawnCount > maxActiveCount {
		spawnCount = maxActiveCount - activeCount
	}
	if spawnCount <= 0 {
		sp.server.NetPriMsgToPlayer(owner, "mmissile.c:TooManyMissiles", 0)
		return 0
	}
	options.Count = spawnCount
	sp.castMissileVolley(spellID, owner, caster, options)
	return 1
}

// missileVolleyDirection_54022E extends the original five jump-table slots
// with alternating pairs for spells with a custom count or spread.
func missileVolleyDirection_54022E(facing server.Dir16, index int, spread uint16) server.Dir16 {
	offset := int16(spread * uint16((index+1)/2))
	if index%2 == 1 {
		offset = -offset
	}
	return server.RoundDir(int(int16(facing) + offset))
}

func (sp *spellMissiles) castMissileVolley(spellID spell.ID, owner, caster *server.Object, options things.MissilesSpell) {
	casterPosition := caster.Pos()
	casterVelocity := caster.Vel()
	spawnDistance := caster.Shape.Circle.Radius + options.Offset
	for index := 0; index < options.Count; index++ {
		direction := missileVolleyDirection_54022E(caster.FacingDirection, index, options.Spread)
		directionVector := direction.Vec()
		spawnPosition := casterPosition.Add(casterVelocity).Add(directionVector.Mul(spawnDistance))
		if !sp.server.MapTraceRay(casterPosition, spawnPosition, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows) {
			continue
		}
		missile := sp.server.NewObjectByTypeID(options.Projectile)
		update := missile.UpdateDataMissile()
		sp.server.CreateObjectAt(missile, owner, spawnPosition)
		speed := float32(sp.server.Rand.Logic.FloatClamp(options.SpeedRndMin, options.SpeedRndMax) * float64(missile.Speed()))
		missile.MovementSpeed = speed
		missile.SetDir(direction)
		missile.HorizontalVelocity = casterVelocity.Add(directionVector.Mul(speed * options.VelMult))
		var aimPosition *types.Pointf
		if caster.Class().Has(object.ClassPlayer) {
			player := caster.ControllingPlayer()
			cursor := player.CursorPos()
			aimPosition = &cursor
		}
		target := sp.server.FindSpellProjectileTarget_540610(aimPosition, missile, 0x20, options.SearchDist, 0, owner)
		update.Owner = owner
		update.Target = target
		update.SpellID = int32(spellID)
	}
	castSound := sp.server.Spells.DefByInd(spellID).GetCastSound()
	sp.server.Audio.EventObj(castSound, caster, 0, 0)
}
