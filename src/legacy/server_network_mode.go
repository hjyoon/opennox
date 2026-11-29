package legacy

var serverNetworkMode uint32

func Get_dword_5d4594_2650652() int { return int(serverNetworkMode) }

func Set_dword_5d4594_2650652(mode int) { serverNetworkMode = uint32(mode) }
