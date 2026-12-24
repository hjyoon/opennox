package server

// MapgenWorkspace holds the archive and decoration index for a generation.
type MapgenWorkspace struct {
	ArchivePath  string
	Archive      []MapgenArchiveEntry
	DecorRecords [][64]byte // GAME.EXE 00526950 builds 64-byte decoration rows.
}

type MapgenArchiveEntry struct {
	Name                  string
	WidthBits, HeightBits uint32
	FileOffset            int32
}
