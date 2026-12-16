package server

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

type armorCreateNativeDeps54C950 struct {
	findDefinition func(uint16) *Modifier
	gameFlag       func(uint32) int32
	loadBalance    func(string) float32
	floatToInt     func(float32) int32
}

func armorCreateNative54C950(obj *Object, deps armorCreateNativeDeps54C950) {
	armorCreate54C950(obj, armorCreateHooks54C950[*Object, *Modifier, *HealthData]{
		loadTypeInd: func(obj *Object) uint16 {
			return obj.TypeInd
		},
		findDefinition: deps.findDefinition,
		loadHealth: func(obj *Object) *HealthData {
			return obj.HealthData
		},
		loadDurability: func(definition *Modifier) uint16 {
			return uint16(definition.Durability)
		},
		storeCurrent: func(health *HealthData, value uint16) {
			health.Cur = value
		},
		storeMaximum: func(health *HealthData, value uint16) {
			health.Max = value
		},
		gameFlag:    deps.gameFlag,
		loadBalance: deps.loadBalance,
		loadCurrent: func(health *HealthData) uint16 {
			return health.Cur
		},
		loadMaximum: func(health *HealthData) uint16 {
			return health.Max
		},
		floatToInt: deps.floatToInt,
	})
}

// ArmorCreate54C950 initializes armor durability without sending the live
// native-width Object, Modifier, or HealthData pointers through the PE32 C
// callback. The legacy function address remains registered as thing.bin
// callback identity by the legacy package.
func (s *Server) ArmorCreate54C950(obj *Object) {
	armorCreateNative54C950(obj, armorCreateNativeDeps54C950{
		findDefinition: func(typeInd uint16) *Modifier {
			return s.Modif.ArmorDefinitionByType_413270(int(typeInd))
		},
		gameFlag: func(flag uint32) int32 {
			if noxflags.HasGame(noxflags.GameFlag(flag)) {
				return 1
			}
			return 0
		},
		loadBalance: func(key string) float32 {
			return legacycrt.Float32TowardZero(s.Balance.Float(key))
		},
		floatToInt: X87TruncateSignedDWORD419A70,
	})
}
