package cryptfile

// activeCryptFile_689028 is the active stream slot at GAME.EXE 00689028.
var activeCryptFile_689028 *CryptFile

func Global() *CryptFile {
	return activeCryptFile_689028
}

func SetGlobal(file *CryptFile) {
	activeCryptFile_689028 = file
}

func OpenGlobal(path string, accessMode Mode, key int) error {
	return OpenGlobal_426910(path, accessMode, key)
}

// OpenGlobal_426910 replaces the open stream in the legacy crypt file slot.
// GAME.EXE PE32 file offset 0x26910.
func OpenGlobal_426910(path string, accessMode Mode, key int) error {
	_ = CloseGlobal_4269F0()
	file, err := OpenFile(path, accessMode, key)
	if err != nil {
		return err
	}
	SetGlobal(file)
	return nil
}

func Close() error {
	return CloseGlobal_4269F0()
}

// CloseGlobal_4269F0 closes the active stream and clears its slot.
// GAME.EXE PE32 file offset 0x269F0.
func CloseGlobal_4269F0() error {
	if activeCryptFile_689028 == nil {
		return nil
	}
	err := activeCryptFile_689028.Close()
	SetGlobal(nil)
	return err
}
