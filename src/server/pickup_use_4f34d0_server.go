package server

// PickupUseRuntime4F34D0 supplies the root-owned object-list operations used
// by UsePickup's nested DefaultPickup call.
type PickupUseRuntime4F34D0 struct {
	DefaultPickup PickupDefaultRuntime4F31E0
}

type pickupUseNativeDeps4F34D0 struct {
	useByNetCode  func(*Object, *Object) int32
	defaultPickup func(*Object, *Object, int32, int32) int32
}

func pickupUseNative4F34D0(
	owner, item *Object,
	reportPickup, reportEquip int32,
	deps pickupUseNativeDeps4F34D0,
) int32 {
	return pickupUse4F34D0(
		owner,
		item,
		reportPickup,
		reportEquip,
		pickupUseHooks4F34D0[*Object]{
			useByNetCode: deps.useByNetCode,
			loadFlagsLow: func(item *Object) uint8 {
				return uint8(item.ObjFlags)
			},
			defaultPickup: deps.defaultPickup,
		},
	)
}

func pickupUseServerDeps4F34D0(
	s *Server,
	runtime PickupUseRuntime4F34D0,
) pickupUseNativeDeps4F34D0 {
	return pickupUseNativeDeps4F34D0{
		useByNetCode: s.UseByNetCode53F8E0,
		defaultPickup: func(owner, item *Object, reportPickup, reportEquip int32) int32 {
			return s.PickupDefault4F31E0(owner, item, reportPickup, reportEquip, runtime.DefaultPickup)
		},
	}
}

// PickupUse4F34D0 binds GAME.EXE's registered four-argument UsePickup
// callback to native-width Object, Use-function, and DefaultPickup paths.
func (s *Server) PickupUse4F34D0(
	owner, item *Object,
	reportPickup, reportEquip int32,
	runtime PickupUseRuntime4F34D0,
) int32 {
	return pickupUseNative4F34D0(
		owner,
		item,
		reportPickup,
		reportEquip,
		pickupUseServerDeps4F34D0(s, runtime),
	)
}
