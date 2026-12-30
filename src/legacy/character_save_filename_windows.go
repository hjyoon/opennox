package legacy

import "golang.org/x/sys/windows"

func decodeCharacterSavePrefix(raw string, _ []uint16) (string, error) {
	if raw == "" {
		return "", nil
	}
	// GAME.EXE 00568340 passes the narrow filename to CreateFileA.
	const windowsANSICodePage = 0
	input := []byte(raw)
	var text [characterSavePrefixBytes]uint16
	count, err := windows.MultiByteToWideChar(windowsANSICodePage, 0, &input[0], int32(len(input)), &text[0], int32(len(text)))
	if err != nil {
		return "", err
	}
	return windows.UTF16ToString(text[:count]), nil
}
