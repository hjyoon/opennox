package server

import (
	"image"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const (
	damageVampirismSound4E0B30   = 163
	damageVampirismFX4E0B30      = 162
	damageVampirismBalance4E0B30 = "VampirismCoeff"
	damageVampirismEnchant4E0B30 = EnchantID(13)
)

// damageVampirismPoint4E0B30 preserves the original signed DWORD coordinates
// before the MSG_FX_VAMP packet retains their low 16 bits.
func damageVampirismPoint4E0B30(pos types.Pointf) image.Point {
	return netFXPointSignedDWORD419A70(pos)
}

// damageApplyVampirism4E0B30 restores the Vampirism side effects shared by
// DefaultDamage and PlayerDamage. Callers validate the four services before
// entering this helper so the observable order remains audio, coefficient,
// healing, and network FX.
func damageApplyVampirism4E0B30(
	source, target, weapon *Object,
	damage int32,
	audio func(int, *Object),
	balanceFloatInd func(string, int) float64,
	adjustHP func(*Object, int32),
	vampirismFX func(int, image.Point, image.Point, uint16),
) {
	audio(damageVampirismSound4E0B30, weapon)
	power := source.UnitBuffPower4FF570(int32(damageVampirismEnchant4E0B30))
	coefficient := legacycrt.Float32TowardZero(balanceFloatInd(damageVampirismBalance4E0B30, int(power)-1))
	product := legacycrt.Mul53TowardZero(float64(coefficient), float64(damage))
	amount := uint16(netFXTruncateSignedDWORD419A70(legacycrt.Float32TowardZero(product)))
	if amount < 1 {
		amount = 1
	}
	adjustHP(source, int32(amount))
	vampirismFX(
		damageVampirismFX4E0B30,
		damageVampirismPoint4E0B30(source.WorldPosition),
		damageVampirismPoint4E0B30(target.WorldPosition),
		amount,
	)
}
