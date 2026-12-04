package cryptfile

// currentFile_689028 is the active file referenced by GAME.EXE 00689028.
var currentFile_689028 *CryptFile

func Global() *CryptFile {
	return currentFile_689028
}

func SetGlobal(cf *CryptFile) {
	currentFile_689028 = cf
}

func OpenGlobal(path string, accessMode Mode, key int) error {
	Close()
	cf, err := OpenFile(path, accessMode, key)
	if err != nil {
		return err
	}
	SetGlobal(cf)
	return nil
}

func Close() error {
	if currentFile_689028 == nil {
		return nil
	}
	err := currentFile_689028.Close()
	SetGlobal(nil)
	return err
}
