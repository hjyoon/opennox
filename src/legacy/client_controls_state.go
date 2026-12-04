package legacy

func Sub_46A4A0() int { return int(int32(*clientChatActive)) }

func QuickbarAbilityTargeting_4611A0() int {
	return int(int32(quickbarControlStorage.targetingAbility))
}

func Sub_470C40(value int) int { return int(guiBarStateNative(0, int32(value), 0)) }

func WOLHostSelectionActive_43AF40() int {
	return int(int32(clientUIWords.lobbyHostSelectionActive_69B55C))
}
