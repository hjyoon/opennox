package legacy

import (
	"encoding/binary"
	"fmt"
	"io"

	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const (
	playerSaveHealthOffset_6552E4 = 527696 // GAME.EXE 0x41A355 stores health used by the restore pass.
	playerSaveManaOffset_6552E8   = 527700 // GAME.EXE 0x41A367 stores mana used by the restore pass.
)

func readServerPlayerSave(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	for {
		id, size, err := readSaveSectionHeader(cf)
		if err != nil || id == 0 {
			return err
		}
		section := findServerSaveSection(id)
		if section == nil {
			if err := cf.Seek(size, io.SeekCurrent); err != nil {
				return err
			}
			continue
		}
		if err := section.read(cf, unit, info); err != nil {
			return fmt.Errorf("read player save section %d", id)
		}
	}
}

func loadServerPlayerSave(path string, index int32) error {
	outer := GetServer()
	players := &outer.S().Players
	player := players.ByInd(ntype.PlayerInd(index))
	if player == nil || player.PlayerUnit == nil {
		return fmt.Errorf("no player unit for save index %d", index)
	}
	unit := player.PlayerUnit
	if err := cryptfile.OpenGlobal(path, cryptfile.ReadOnly, crypt.SaveKey); err != nil {
		return err
	}
	cf := cryptfile.Global()
	if noxflags.HasGame(noxflags.GameModeCoop) {
		GodModeController4EF500(0)
	}
	savedHealth := memmap.PtrUint32(0x5D4594, playerSaveHealthOffset_6552E4)
	savedMana := memmap.PtrUint32(0x5D4594, playerSaveManaOffset_6552E8)
	*savedHealth = uint32(uint16(Nox_xxx_unitGetHP_4EE780(unit)))
	*savedMana = uint32(uint16(UnitCurrentMana_4EEC80(unit)))
	playerResetCall4EFF10(unit)
	players.SetPlayerSaveLoading_419E10(unit, 1)

	if err := readServerPlayerSave(cf, unit, player.Info()); err != nil {
		for item := unit.InvFirstItem; item != nil; {
			next := item.InvNextItem
			outer.DelayedDelete(item)
			item = next
		}
		players.SetPlayerSaveLoading_419E10(unit, 0)
		cryptfile.Close()
		return err
	}
	cryptfile.Close()
	playerSyncLevelCall4EF140(unit)
	maximumHP := uint32(uint16(Nox_xxx_unitGetMaxHP_4EE7A0(unit)))
	unitDamageClearCall4EE5E0(unit, int32(maximumHP-*savedHealth))
	maximumMana := uint32(uint16(Nox_xxx_playerGetMaxMana_4EECB0(unit)))
	subtractPlayerMana_4EEBF0(unit, int32(maximumMana-*savedMana))
	playerHPInitCall4EE730(unit)
	players.SetPlayerSaveLoading_419E10(unit, 0)
	return nil
}

type playerSaveWireHeader struct {
	id           uint32
	payloadBytes uint32
	lengthStart  int64
	payloadStart int64
}

// Both wire paths read the ID from the stream, then align to the next cipher
// block for the section length. The 0041CC50 size pass uses positions on a
// best-effort basis. The copy pass requires valid positions to slice the data.
func readPlayerSaveWireHeader(f *binfile.Binfile, checkOffsets bool) (playerSaveWireHeader, error) {
	var header playerSaveWireHeader
	var word [4]byte
	if _, err := io.ReadFull(f, word[:]); err != nil {
		return header, err
	}
	header.id = binary.LittleEndian.Uint32(word[:])
	if header.id == 0 {
		return header, nil
	}
	start, err := f.Seek(0, io.SeekCurrent)
	if err != nil && checkOffsets {
		return header, err
	}
	if n, err := f.ReadAligned(word[:]); err != nil {
		return header, err
	} else if n != len(word) && checkOffsets {
		return header, io.ErrUnexpectedEOF
	}
	end, err := f.Seek(0, io.SeekCurrent)
	if err != nil && checkOffsets {
		return header, err
	}
	header.lengthStart, header.payloadStart = start, end
	header.payloadBytes = binary.LittleEndian.Uint32(word[:])
	return header, nil
}

// CountServerPlayerSaveWireBytes_41CC9F measures the original server section
// span after the file was opened and keyed. GAME.EXE PE32 file offset 0x1CC9F.
func CountServerPlayerSaveWireBytes_41CC9F(f *binfile.Binfile) int64 {
	var size int64
	for {
		header, err := readPlayerSaveWireHeader(f, false)
		if err != nil {
			return size
		}
		if header.id == 0 {
			return size + 4
		}
		payloadBytes := int64(header.payloadBytes)
		if findServerSaveSection(header.id) != nil {
			size += 4 + header.payloadStart - header.lengthStart + payloadBytes
		}
		_ = f.FileSeek(payloadBytes, io.SeekCurrent)
	}
}

func serverPlayerSaveWire(path string) ([]byte, error) {
	f, err := binfile.BinfileOpen(path, binfile.ReadOnly)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := f.SetKey(crypt.SaveKey); err != nil {
		return nil, err
	}
	stat, err := f.File.Stat()
	if err != nil {
		return nil, err
	}
	var wire []byte
	for {
		header, err := readPlayerSaveWireHeader(f, true)
		if err != nil {
			return nil, err
		}
		if header.id == 0 {
			return binary.LittleEndian.AppendUint32(wire, 0), nil
		}
		size := int64(int32(header.payloadBytes))
		lengthHeaderBytes := header.payloadStart - header.lengthStart
		if size < 0 || size > stat.Size()-header.payloadStart || lengthHeaderBytes < 4 {
			return nil, fmt.Errorf("invalid player save section %d length %d", header.id, size)
		}
		if findServerSaveSection(header.id) == nil {
			if err := f.FileSeek(size, io.SeekCurrent); err != nil {
				return nil, err
			}
			continue
		}
		lengthBytes, offset := int(lengthHeaderBytes), len(wire)
		wire = append(wire, make([]byte, lengthBytes+4+int(size))...)
		binary.LittleEndian.PutUint32(wire[offset:], header.id)
		binary.LittleEndian.PutUint32(wire[offset+lengthBytes-4:], uint32(size))
		if _, err := io.ReadFull(f, wire[offset+lengthBytes+4:]); err != nil {
			return nil, err
		}
	}
}

func LoadServerPlayerSave_41A2E0(path string, playerIndex ntype.PlayerInd) int {
	return bool2int(loadServerPlayerSave(path, int32(playerIndex)) == nil)
}

func CopyServerPlayerSaveWire_41CAC0(path string, destination []byte) {
	wire, err := serverPlayerSaveWire(path)
	if err == nil && len(destination) >= len(wire) {
		copy(destination, wire)
	}
}
