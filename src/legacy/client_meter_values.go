package legacy

func setClientStamina(current, maximum int32) int32 {
	meter := &clientTubeMeters[equippedWeaponTube]
	meter.current, meter.maximum = uint32(current), uint32(maximum)
	if current != maximum {
		MarkLegacyInputSlotFrame_4160D0(17)
		return 17
	}
	return current
}

func hideClientCharges() {
	for i := weaponChargesTube; i <= weaponChargeLabel; i++ {
		if win := clientTubeMeters[i].win; win != nil {
			win.Hide()
		}
	}
}

func setClientCharges(current, maximum int32) int32 {
	for i := weaponChargesTube; i <= weaponChargeLabel; i++ {
		if win := clientTubeMeters[i].win; win != nil {
			win.Show()
		}
	}
	for i := weaponChargesTube; i <= weaponChargeLabel; i++ {
		meter := &clientTubeMeters[i]
		meter.current, meter.maximum = uint32(current), uint32(maximum)
	}
	return current
}
