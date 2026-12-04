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

type serverPlayerSaveReader func(*cryptfile.CryptFile, *server.Object, *server.PlayerInfo) error

var serverPlayerSaveReaders = map[uint32]serverPlayerSaveReader{
	2: playerAttribReadRuntime41A590,
	3: func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerStatusReadRuntime41AA30(cf, unit)
	},
	4: func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerInventoryReadRuntime41AC30(cf, unit)
	},
	5: func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerSpellbookReadRuntime41B660(cf, unit)
	},
	6: func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerEnchantmentReadRuntime41B9C0(cf, unit)
	},
	8: func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerFieldbookReadRuntime41B420(cf, unit)
	},
	9: func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerJournalReadRuntime41BEC0(cf, unit)
	},
	0x0a: func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerGameReadRuntime41C080(cf, unit)
	},
	0x0b: func(cf *cryptfile.CryptFile, _ *server.Object, _ *server.PlayerInfo) error {
		if cf.ReadWriteAlign() == 0 {
			return io.ErrUnexpectedEOF
		}
		return nil
	},
}

func readServerPlayerSave(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	for {
		id, size, err := readSaveSectionHeader(cf)
		if err != nil || id == 0 {
			return err
		}
		reader, known := serverPlayerSaveReaders[id]
		if !known {
			if err := cf.Seek(size, io.SeekCurrent); err != nil {
				return err
			}
			continue
		}
		if err := reader(cf, unit, info); err != nil {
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
	playerManaSubCall4EEBF0(unit, int32(maximumMana-*savedMana))
	playerHPInitCall4EE730(unit)
	players.SetPlayerSaveLoading_419E10(unit, 0)
	return nil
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
	var word [4]byte
	var wire []byte
	for {
		if _, err := io.ReadFull(f, word[:]); err != nil {
			return nil, err
		}
		id := binary.LittleEndian.Uint32(word[:])
		if id == 0 {
			return binary.LittleEndian.AppendUint32(wire, 0), nil
		}
		start, err := f.Seek(0, io.SeekCurrent)
		if err != nil {
			return nil, err
		}
		if n, err := f.ReadAligned(word[:]); err != nil {
			return nil, err
		} else if n != len(word) {
			return nil, io.ErrUnexpectedEOF
		}
		end, err := f.Seek(0, io.SeekCurrent)
		if err != nil {
			return nil, err
		}
		size := int64(int32(binary.LittleEndian.Uint32(word[:])))
		if size < 0 || size > stat.Size()-end || end-start < 4 {
			return nil, fmt.Errorf("invalid player save section %d length %d", id, size)
		}
		if _, keep := serverPlayerSaveReaders[id]; !keep {
			if err := f.FileSeek(size, io.SeekCurrent); err != nil {
				return nil, err
			}
			continue
		}
		header, offset := int(end-start), len(wire)
		wire = append(wire, make([]byte, header+4+int(size))...)
		binary.LittleEndian.PutUint32(wire[offset:], id)
		binary.LittleEndian.PutUint32(wire[offset+header-4:], uint32(size))
		if _, err := io.ReadFull(f, wire[offset+header+4:]); err != nil {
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
