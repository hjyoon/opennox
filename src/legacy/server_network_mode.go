package legacy

// GAME.EXE 0043AF50 sets this word when the primary connection mode is 1.
var internetGameFlag_85B7B0 uint32

func InternetGameFlag_85B7B0() int { return int(internetGameFlag_85B7B0) }

func SetInternetGameFlag_85B7B0(flag int) { internetGameFlag_85B7B0 = uint32(flag) }

func usesInternetServerControls() bool {
	// The Westwood browser advertises Internet games over the Go transport.
	return internetGameFlag_85B7B0 == 1 || GetServer().S().Announce
}
