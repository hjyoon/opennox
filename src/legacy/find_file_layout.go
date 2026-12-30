package legacy

// findFileTime is the pair of DWORDs in the Windows FILETIME record.
type findFileTime struct{ low, high uint32 }

type WIN32_FIND_DATAA struct {
	FileAttributes     uint32
	ftCreationTime     findFileTime
	ftLastAccessTime   findFileTime
	ftLastWriteTime    findFileTime
	nFileSizeHigh      uint32
	nFileSizeLow       uint32
	dwReserved0        uint32
	dwReserved1        uint32
	cFileName          [260]byte
	cAlternateFileName [14]byte
}

const (
	findFileAttributeDirectory = 0x10
	invalidFindFileHandle      = ^uintptr(0)
)

func FindClose(handle uintptr) { closeFileSearch(handle) }
