package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func spellShieldDamageNative52F690(s *server.Server, target *server.Object, amount int32) {
	server.SpellShieldDamage52F690(
		s.Spells.Dur.SpellDurationFirst4FE930(), target, amount,
		server.SpellShieldDamageRuntime52F690{
			Cancel: func(record *server.DurSpell) {
				_ = s.Spells.Dur.SpellDurationCancel4FE9D0(record)
			},
			BuffOff: Nox_xxx_spellBuffOff_4FF5B0,
		},
	)
}

func spellShieldReduceDamageNative52F710(
	s *server.Server,
	target *server.Object,
	damage *int32,
	typ object.DamageType,
	source *server.Object,
) {
	server.SpellShieldReduceDamage52F710(
		target, damage, typ, source,
		server.SpellShieldReduceDamageRuntime52F710{
			Audio: func(id int, object *server.Object) {
				s.Audio.EventObj(sound.ID(id), object, 0, 0)
			},
			ShieldFX: func(target, source *server.Object) {
				var sourcePos *types.Pointf
				if source != nil {
					sourcePos = &source.WorldPosition
				}
				s.SendShieldFX523670(target, sourcePos)
			},
			CurrentHP: server.UnitGetHP4EE780,
			SetHP:     Nox_xxx_unitSetHP_4E4560,
			ShieldDamage: func(target *server.Object, amount int32) {
				spellShieldDamageNative52F690(s, target, amount)
			},
			FrontBlock: func(target, source *server.Object) bool {
				return Nox_server_testTwoPointsAndDirection_4E6E50(
					target.WorldPosition, int16(target.FacingDirection), source.PreviousPosition,
				)&1 != 0
			},
			Frame: s.Frame,
		},
	)
}
