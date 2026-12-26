package legacy

var clientConnectionWord_69B828 uint32

// ClientConnectionWord_43C700 returns the original connection DWORD.
func ClientConnectionWord_43C700() uint32 {
	return clientConnectionWord_69B828
}

// SwapClientConnectionWord_69B828 replaces the stored word without running
// the disconnect transition.
func SwapClientConnectionWord_69B828(word uint32) uint32 {
	previous := clientConnectionWord_69B828
	clientConnectionWord_69B828 = word
	return previous
}

// SetClientConnectionWord_43C720 stores the word before closing server options
// and clearing the acquired-settings flag on a transition to zero.
func SetClientConnectionWord_43C720(word uint32) {
	previous := SwapClientConnectionWord_69B828(word)
	if word == 0 && previous != 0 {
		settings := clientGameSettingsState(activeGameSettingsWorld())
		closeServerOptionsWindow_4597E0(false)
		settings.Acquired_62F18C = 0
	}
}
