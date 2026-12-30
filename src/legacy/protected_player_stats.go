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

func setPlayerProtectedIntegerStat_56F780(token, value uint32) int32 {
	return updatePlayerProtectedStat(token, func(uint32) uint32 { return value })
}

func setPlayerProtectedByteStat_56F820(token uint32, value uint8) int32 {
	return setPlayerProtectedIntegerStat_56F780(token, uint32(value))
}

func setPlayerProtectedFloatStat_56F8C0(token uint32, value float32) int32 {
	return setPlayerProtectedIntegerStat_56F780(token, uint32(x87TruncQwordLow(float64(value))))
}

func addPlayerProtectedStat(token, delta uint32) int32 {
	return updatePlayerProtectedStat(token, func(value uint32) uint32 { return value + delta })
}

func addPlayerProtectedByteStat_56F980(token uint32, delta uint8) int32 {
	return addPlayerProtectedStat(token, uint32(delta))
}

func addPlayerProtectedExperience_56FA40(token uint32, delta float32) int32 {
	return updatePlayerProtectedStat(token, func(value uint32) uint32 {
		return uint32(x87TruncQwordLow(addFloat64TowardZero(float64(value), float64(delta))))
	})
}

func Nox_xxx_playerResetProtectionCRC_56F7D0(token uint32, value int) {
	setPlayerProtectedIntegerStat_56F780(token, uint32(value))
}
