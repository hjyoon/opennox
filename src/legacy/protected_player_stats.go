package legacy

const minimumPlayerProtectionToken = 0x2734945f

func updatePlayerProtectedStat(token uint32, update func(uint32) uint32) int32 {
	if int32(token) < minimumPlayerProtectionToken {
		return int32(token)
	}
	record := findPlayerProtectionRecord_56F590(token)
	if record == nil {
		return 0
	}
	oldValue := record.value
	playerProtectionState.checksum ^= oldValue
	key := playerProtectionState.key
	newValue := update(oldValue^key) ^ key
	record.value = newValue
	playerProtectionState.checksum ^= newValue
	return refreshPlayerProtectionRecords_56F5C0()
}

func setPlayerProtectedStat(token, value uint32) int32 {
	return updatePlayerProtectedStat(token, func(uint32) uint32 { return value })
}

func addPlayerProtectedStat(token, delta uint32) int32 {
	return updatePlayerProtectedStat(token, func(value uint32) uint32 { return value + delta })
}

func addPlayerProtectedExperience_56FA40(token uint32, delta float32) int32 {
	return updatePlayerProtectedStat(token, func(value uint32) uint32 {
		return uint32(x87TruncQwordLow(addFloat64TowardZero(float64(value), float64(delta))))
	})
}

func Nox_xxx_playerResetProtectionCRC_56F7D0(token uint32, value int) {
	setPlayerProtectedStat(token, uint32(value))
}
