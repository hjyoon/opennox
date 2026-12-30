package legacy

import "unsafe"

func globalStateNativeSlot(index int) unsafe.Pointer {
	switch uint32(index) {
	case 0, 1:
		return unsafe.Pointer(&worldOwnerStorage.localClientPlayerWord_853BB0)
	case 2:
		return unsafe.Pointer(&clientItemStorageNative.secondarySelected)
	case 3:
		return unsafe.Pointer(&quickbarControlStorage.left)
	case 4:
		return unsafe.Pointer(&clientItemStorageNative.equippedItemCode)
	case 5:
		return unsafe.Pointer(&serverKeySharingMode_716624)
	case 6:
		return unsafe.Pointer(&tradeActive_716D98)
	case 7:
		return unsafe.Pointer(&clientUIWords.shopMode_6E0918)
	case 8:
		return unsafe.Pointer(&gameSetupWindows.help)
	case 9:
		return unsafe.Pointer(&gameSetupWindows.connectionDialog_7131E8)
	case 10:
		return unsafe.Pointer(&legacyAddressableWords.sentryRayCount_7170DC)
	case 11:
		return unsafe.Pointer(&legacyAddressableWords.floorStampPass_5ACD44)
	case 12:
		return unsafe.Pointer(mapgenLastWaypoint_833960)
	case 13, 14:
		return unsafe.Pointer(&legacyAddressableWords.minimapZoom_5AB6F0)
	case 15:
		return unsafe.Pointer(&clientTubeMeters[0].current)
	case 16:
		return unsafe.Pointer(&clientTubeMeters[0].maximum)
	default:
		return nil
	}
}

func globalStateNativeWord(index int) *uint32 {
	return (*uint32)(globalStateNativeSlot(index))
}

func globalStateNativePointer(index int) unsafe.Pointer {
	return *(*unsafe.Pointer)(globalStateNativeSlot(index))
}

func globalStateNativeValue(index int) int32 {
	switch index {
	case 0:
		return int32(Nox_xxx_clientIsObserver_4372E0())
	case 1:
		return localPlayerSaveLevel_467590()
	case 2:
		return int32(alternateInventoryItemCode_4678B0())
	case 3:
		return int32(bool2int(globalStateNativePointer(3) != nil))
	case 4:
		return int32(lastInventoryQuiverCode_4678C0())
	case 5:
		return int32(serverKeySharingMode_4BFD30())
	case 6:
		return int32(clientTradeState_4C12C0())
	case 7:
		return int32(bool2int(shopStockModeActive_479870()))
	case 8:
		return int32(bool2int(hasServerHelpWindow_49C810()))
	case 9:
		return int32(bool2int(hasConnectionTypeDialog_49CB40()))
	case 15:
		return clientCurrentHealth_470CC0()
	case 16:
		return clientMaximumHealth_470CD0()
	}
	panic("invalid global value entry")
}

func globalStateNativeMutate(index int) {
	if index == 12 {
		storeForeignPointer(globalStateNativeSlot(index), nil)
		return
	}
	word := globalStateNativeWord(index)
	switch index {
	case 10:
		*word = 0
	case 11:
		ResetFloorStampPass_481410()
	case 13:
		Nox_client_mapZoomIn_4724E0()
	case 14:
		Nox_client_mapZoomOut_472500()
	default:
		panic("invalid global mutation entry")
	}
}
