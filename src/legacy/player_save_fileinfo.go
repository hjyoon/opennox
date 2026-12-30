package legacy

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	CurrentPlayerSaveInfoOffset_85DEE0 = 10980 // GAME.EXE 0x41C44D supplies the file info record.
	playerFileInfoMapVersion           = 11    // GAME.EXE 0x41C6CD.
	playerFileInfoStageVersion         = 12    // GAME.EXE 0x41C743.
)

func clientSaveFileInfo() *server.SaveGameInfo {
	return memmap.PtrT[server.SaveGameInfo](0x85B3FC, CurrentPlayerSaveInfoOffset_85DEE0)
}

func saveFileInfoBytes(cf *cryptfile.CryptFile, buf []byte) error {
	count, err := cf.ReadWrite(buf)
	if cf.ReadOnly() && len(buf) == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	if len(buf) != count {
		if cf.ReadOnly() {
			return io.ErrUnexpectedEOF
		}
		return io.ErrShortWrite
	}
	return nil
}

func saveFileInfoString(cf *cryptfile.CryptFile, buf []byte, path bool) error {
	size := alloc.StrLenS(buf)
	if path {
		value, err := cf.ReadWriteU16(uint16(size))
		if err != nil {
			return err
		}
		size = int(int16(value))
	} else {
		value, err := cf.ReadWriteU8(byte(size))
		if err != nil {
			return err
		}
		size = int(value)
	}
	if size < 0 || size >= len(buf) {
		return fmt.Errorf("save text length %d exceeds %d bytes", size, len(buf)-1)
	}
	if err := saveFileInfoBytes(cf, buf[:size]); err != nil {
		return err
	}
	if cf.ReadOnly() {
		buf[size] = 0
	}
	return nil
}

func transferSaveFileInfoTime_41C528(cf *cryptfile.CryptFile, timestamp *server.SystemTime) error {
	*timestamp = systemLocalTime()
	for _, word := range [...]*uint16{
		&timestamp.Year, &timestamp.Month, &timestamp.DayOfWeek, &timestamp.Day,
		&timestamp.Hour, &timestamp.Minute, &timestamp.Second, &timestamp.Milliseconds,
	} {
		value, err := cf.ReadWriteU16(*word)
		*word = value
		if err != nil {
			return err
		}
	}
	return nil
}

func transferSaveFileInfoAppearance_41C596(cf *cryptfile.CryptFile, player *server.SavePlayerInfo) error {
	// The serialized RGB order starts with hair at PE32 +3, then skin at +0.
	for _, color := range [...]*types.RGB{
		&player.HairColor, &player.SkinColor, &player.MustacheColor, &player.GoateeColor, &player.BeardColor,
	} {
		item := [3]byte{color.R, color.G, color.B}
		err := saveFileInfoBytes(cf, item[:])
		if cf.ReadOnly() {
			*color = types.RGB{R: item[0], G: item[1], B: item[2]}
		}
		if err != nil {
			return err
		}
	}
	for _, index := range [...]*byte{
		&player.PantsColor, &player.Shirt1Color, &player.Shirt2Color, &player.Shoes1Color, &player.Shoes2Color,
	} {
		value, err := cf.ReadWriteU8(*index)
		*index = value
		if err != nil {
			return err
		}
	}
	return nil
}

func transferSaveFileInfoName_41C611(cf *cryptfile.CryptFile, player *server.SavePlayerInfo) error {
	size, err := cf.ReadWriteU8(byte(alloc.StrLenS(player.NameBuf[:])))
	if err != nil {
		return err
	}
	if int(size) >= len(player.NameBuf) {
		return fmt.Errorf("save player name length %d exceeds %d code units", size, len(player.NameBuf)-1)
	}
	var encoded [2 * len(server.SavePlayerInfo{}.NameBuf)]byte
	words := player.NameBuf[:size]
	item := encoded[:2*len(words)]
	for i, word := range words {
		binary.LittleEndian.PutUint16(item[2*i:], word)
	}
	// 0041C649 and 0041C670 transfer the complete name as one item.
	err = saveFileInfoBytes(cf, item)
	if cf.ReadOnly() {
		for i := range words {
			words[i] = binary.LittleEndian.Uint16(item[2*i:])
		}
		if err == nil {
			player.NameBuf[size] = 0
		}
	}
	return err
}

func saveFileInfoSection(cf *cryptfile.CryptFile, info *server.SaveGameInfo) error {
	if cf == nil {
		return errors.New("player file info requires an open crypt file")
	}
	version, err := cf.ReadWriteU16(playerFileInfoStageVersion)
	if err != nil {
		return err
	}
	if int16(version) > playerFileInfoStageVersion {
		return fmt.Errorf("unsupported player file info version %d", version)
	}

	if noxflags.HasGame(noxflags.GameOnline) {
		info.Flags &^= 1
		if noxflags.HasGame(noxflags.GameModeQuest) || *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 || *legacyQuestStateWord(QuestJoinSelectionOffset_750458) != 0 {
			info.Flags |= 4
		} else {
			info.Flags |= 2
		}
	} else {
		info.Flags = info.Flags&^6 | 1
	}
	info.Flags, err = cf.ReadWriteU32(info.Flags)
	if err != nil {
		return err
	}
	if err := saveFileInfoString(cf, info.PathBuf[:], true); err != nil {
		return err
	}
	if err := saveFileInfoString(cf, info.FileNameBuf[:], false); err != nil {
		return err
	}

	if err := transferSaveFileInfoTime_41C528(cf, &info.Timestamp); err != nil {
		return err
	}
	if err := transferSaveFileInfoAppearance_41C596(cf, &info.Player); err != nil {
		return err
	}
	if err := transferSaveFileInfoName_41C611(cf, &info.Player); err != nil {
		return err
	}
	info.Player.PlayerClassVal, err = cf.ReadWriteU8(info.Player.PlayerClassVal)
	if err != nil {
		return err
	}
	info.Player.IsFemaleVal, err = cf.ReadWriteU8(0)
	if err != nil {
		return err
	}
	if !cf.ReadOnly() {
		info.PlayerLevel = byte(localPlayerSaveLevel_467590())
	}
	info.PlayerLevel, err = cf.ReadWriteU8(info.PlayerLevel)
	if err != nil {
		return err
	}
	if int16(version) >= playerFileInfoMapVersion {
		length := copy(info.MapNameBuf[:len(info.MapNameBuf)-1], CurrentMapName_409B40())
		info.MapNameBuf[length] = 0
		if err := saveFileInfoString(cf, info.MapNameBuf[:], false); err != nil {
			return err
		}
	}
	if int16(version) < playerFileInfoStageVersion {
		info.Stage = 0
		return nil
	}
	info.Stage, err = cf.ReadWriteU8(info.Stage)
	return err
}

func TransferSaveFileInfo_41C3B0(cf *cryptfile.CryptFile) error {
	return saveFileInfoSection(cf, clientSaveFileInfo())
}

func localPlayerSaveLevel_467590() int32 {
	player := (*server.Player)(alloc.PointerFromNativeWord(worldOwnerStorage.localClientPlayerWord_853BB0))
	if player == nil {
		return 1
	}
	return int32(int8(player.Level))
}
