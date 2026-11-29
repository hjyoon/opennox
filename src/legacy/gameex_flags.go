package legacy

var gameExFlags uint32 = 0x1e

func Get_gameex_flags() uint32 {
	return gameExFlags
}

func Get_gameex_flags_ptr() *uint32 {
	return &gameExFlags
}
