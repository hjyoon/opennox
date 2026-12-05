package legacy

// ChatInputActive_46A4A0 reads the PE32 chat-input state at 006D8538.
func ChatInputActive_46A4A0() int { return int(int32(*clientChatActive_6D8538)) }

func QuickbarAbilityTargeting_4611A0() int {
	return int(int32(quickbarControlStorage.targetingAbility))
}

// SetHealthMeterPoisoned_470C40 writes 006DFFDC and selects the health colors.
func SetHealthMeterPoisoned_470C40(poisoned int) int {
	return int(guiBarStateNative(0, int32(poisoned), 0))
}

func WOLHostSelectionActive_43AF40() int {
	return int(int32(clientUIWords.lobbyHostSelectionActive_69B55C))
}
