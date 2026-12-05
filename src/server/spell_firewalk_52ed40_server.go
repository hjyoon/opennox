package server

import (
	"math"

	"github.com/opennox/libs/types"
)

// SpellFirewalkRuntime52ED40 supplies explicit world-service boundaries.
// The standalone API retains nearest rounding; production selects startup
// PC53/chop. SpawnFlame retains the earlier standalone callout API.
type SpellFirewalkRuntime52ED40 struct {
	SpawnFlame      func(kind int, position types.Pointf)
	LoadTypeID      func(int) uint32
	StoreTypeID     func(int, uint32)
	LookupType      func(string) uint32
	NewObject       func(uint32) *Object
	CreateAt        func(*Object, types.Pointf)
	Audio           func(types.Pointf)
	Decay           func(*Object, uint32)
	TickRate        func() uint32
	RoundTowardZero bool
}

// SpellFirewalkUpdate52ED40 binds the duration callback to native Go fields.
// EffectData0 through EffectData3 retain the four original float32 bit patterns.
//
//go:noinline
func (s *Server) SpellFirewalkUpdate52ED40(record *DurSpell, runtime SpellFirewalkRuntime52ED40) int32 {
	return spellFirewalkUpdate52ED40(record, firewalkHooks52ED40[*DurSpell, *Object]{
		loadTarget:               func(record *DurSpell) *Object { return record.Target },
		loadFlags:                func(target *Object) uint32 { return uint32(target.ObjFlags) },
		loadStartFrame:           func(record *DurSpell) uint32 { return record.StartFrame },
		loadInitializationMarker: func(record *DurSpell) uint32 { return record.InitializationMarker },
		storeInitializationMarker: func(record *DurSpell, frame uint32) {
			record.InitializationMarker = frame
		},
		loadPosition: func(target *Object) types.Pointf { return target.WorldPosition },
		loadRadius:   func(target *Object) float32 { return target.Shape.Circle.Radius },
		loadPrevious: func(record *DurSpell) types.Pointf {
			return types.Pointf{
				X: math.Float32frombits(uint32(record.EffectData0)),
				Y: math.Float32frombits(uint32(record.EffectData1)),
			}
		},
		storePrevious: func(record *DurSpell, position types.Pointf) {
			record.EffectData0 = int32(math.Float32bits(position.X))
			record.EffectData1 = uintptr(math.Float32bits(position.Y))
		},
		loadAnchor: func(record *DurSpell) types.Pointf {
			return types.Pointf{
				X: math.Float32frombits(record.EffectData2),
				Y: math.Float32frombits(record.EffectData3),
			}
		},
		storeAnchor: func(record *DurSpell, position types.Pointf) {
			record.EffectData2 = math.Float32bits(position.X)
			record.EffectData3 = math.Float32bits(position.Y)
		},
		loadLevel:       func(record *DurSpell) uint32 { return record.Level },
		randomInt:       func(min, max int) int { return s.Rand.Logic.IntClamp(min, max) },
		spawnFlame:      runtime.SpawnFlame,
		loadTypeID:      runtime.LoadTypeID,
		storeTypeID:     runtime.StoreTypeID,
		nameID:          runtime.LookupType,
		allocateFlame:   runtime.NewObject,
		createFlame:     runtime.CreateAt,
		audioFlame:      runtime.Audio,
		decayFlame:      runtime.Decay,
		tickRate:        runtime.TickRate,
		roundTowardZero: runtime.RoundTowardZero,
	})
}
