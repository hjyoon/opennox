package server

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/sound"
)

func (s *Server) playBreakableMaterialHit_532EC0(emitter *Object, material uint16) {
	switch material {
	case 0x8:
		s.Audio.EventObj(sound.SoundHitWoodBreakable, emitter, 0, 0)
	case 0x10:
		s.Audio.EventObj(sound.SoundHitMetalBreakable, emitter, 0, 0)
	case 0x20:
		s.Audio.EventObj(sound.SoundHitStoneBreakable, emitter, 0, 0)
	case 0x40:
		s.Audio.EventObj(sound.SoundHitEarthBreakable, emitter, 0, 0)
	case 0x400:
		s.Audio.EventObj(sound.SoundHitEarthBreakable, emitter, 0, 0)
	case 0x1000:
		s.Audio.EventObj(sound.SoundHitMagicBreakable, emitter, 0, 0)
	}
}
func (s *Server) PlayBreakableWallHit_533010(wallMaterial uint16, emitter *Object) int {
	if emitter != nil {
		s.playBreakableMaterialHit_532EC0(emitter, wallMaterial)
	}
	return 1
}
func (s *Server) PlayMaterialImpact_532930(emitter *Object, targetMaterial uint16, sourceMaterial uint16) {
	if int32(targetMaterial) <= 32 {
		if int32(targetMaterial) == 32 {
			if int32(sourceMaterial) > 16 {
				if int32(sourceMaterial) == 32 {
					s.Audio.EventObj(848, emitter, 0, 0)
				} else if int32(sourceMaterial) == 0x2000 {
					s.Audio.EventObj(868, emitter, 0, 0)
				}
			} else if int32(sourceMaterial) == 16 {
				s.Audio.EventObj(858, emitter, 0, 0)
			} else {
				switch sourceMaterial {
				case 1, 2, 4:
					s.Audio.EventObj(863, emitter, 0, 0)
				case 8:
					s.Audio.EventObj(853, emitter, 0, 0)
				default:
					return
				}
			}
		} else {
			switch targetMaterial {
			case 1, 2, 4:
				if int32(sourceMaterial) > 16 {
					if int32(sourceMaterial) == 32 {
						s.Audio.EventObj(852, emitter, 0, 0)
					} else if int32(sourceMaterial) == 0x2000 {
						s.Audio.EventObj(872, emitter, 0, 0)
					}
				} else if int32(sourceMaterial) == 16 {
					s.Audio.EventObj(862, emitter, 0, 0)
				} else {
					switch sourceMaterial {
					case 1, 2, 4:
						s.Audio.EventObj(867, emitter, 0, 0)
					case 8:
						s.Audio.EventObj(857, emitter, 0, 0)
					default:
						return
					}
				}
			case 8:
				if int32(sourceMaterial) > 16 {
					if int32(sourceMaterial) == 32 {
						s.Audio.EventObj(850, emitter, 0, 0)
					} else if int32(sourceMaterial) == 0x2000 {
						s.Audio.EventObj(870, emitter, 0, 0)
					}
				} else if int32(sourceMaterial) == 16 {
					s.Audio.EventObj(860, emitter, 0, 0)
				} else {
					switch sourceMaterial {
					case 1, 2, 4:
						s.Audio.EventObj(865, emitter, 0, 0)
					case 8:
						s.Audio.EventObj(855, emitter, 0, 0)
					default:
						return
					}
				}
			case 0x10:
				if int32(sourceMaterial) > 16 {
					if int32(sourceMaterial) == 32 {
						s.Audio.EventObj(851, emitter, 0, 0)
					} else if int32(sourceMaterial) == 0x2000 {
						s.Audio.EventObj(871, emitter, 0, 0)
					}
				} else if int32(sourceMaterial) == 16 {
					s.Audio.EventObj(861, emitter, 0, 0)
				} else {
					switch sourceMaterial {
					case 1, 2, 4:
						s.Audio.EventObj(866, emitter, 0, 0)
					case 8:
						s.Audio.EventObj(856, emitter, 0, 0)
					default:
						return
					}
				}
			default:
				return
			}
		}
		return
	}
	if int32(targetMaterial) != 64 && int32(targetMaterial) != 1024 {
		if int32(targetMaterial) != 0x2000 {
			return
		}
		if int32(sourceMaterial) > 16 {
			if int32(sourceMaterial) == 32 {
				s.Audio.EventObj(868, emitter, 0, 0)
				return
			}
			if int32(sourceMaterial) != 0x2000 {
				return
			}
		} else if int32(sourceMaterial) != 16 {
			switch sourceMaterial {
			case 1, 2, 4:
				s.Audio.EventObj(872, emitter, 0, 0)
			case 8:
				s.Audio.EventObj(870, emitter, 0, 0)
			default:
				return
			}
			return
		}
		s.Audio.EventObj(871, emitter, 0, 0)
		return
	}
	if int32(sourceMaterial) > 16 {
		if int32(sourceMaterial) == 32 {
			s.Audio.EventObj(849, emitter, 0, 0)
		} else if int32(sourceMaterial) == 0x2000 {
			s.Audio.EventObj(869, emitter, 0, 0)
		}
	} else if int32(sourceMaterial) == 16 {
		s.Audio.EventObj(859, emitter, 0, 0)
	} else {
		switch sourceMaterial {
		case 1, 2, 4:
			s.Audio.EventObj(864, emitter, 0, 0)
		case 8:
			s.Audio.EventObj(854, emitter, 0, 0)
		default:
			return
		}
	}
}
func (s *Server) PlaySolidWallHit_532FE0(wallMaterial uint16, emitter *Object) int {
	if emitter != nil {
		s.PlayMaterialImpact_532930(emitter, wallMaterial, emitter.Material)
	}
	return 1
}

func Nox_xxx_soundDefaultDamageSound_532E20(target *Object, source *Object) int {
	if target != nil && target.Class().HasAny(object.ClassWeapon|object.ClassWand) && target.InvHolder != nil {
		return 1
	}
	s := target.Server()
	if !(source != nil && source.Material != 0x4000 && usesMaterialDamageSound_532F70(int32(target.DamageType)) != 0) {
		return 1
	}
	health := target.HealthData
	if health != nil && health.Max != 0 && usesBreakableMaterialHit_532FB0(target.Material) != 0 {
		s.playBreakableMaterialHit_532EC0(target, target.Material)
		return 1
	}
	s.PlayMaterialImpact_532930(target, target.Material, source.Material)
	return 1
}

func usesMaterialDamageSound_532F70(damageType int32) int32 {
	switch damageType {
	case 0, 2, 3, 10, 11:
		return 1
	default:
		return 0
	}
}

func usesBreakableMaterialHit_532FB0(material uint16) int32 {
	switch material {
	case 8, 32, 64:
		return 1
	default:
		return 0
	}
}
