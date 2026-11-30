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
		id, size, err := readClientSaveHeader(cf)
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
	hp := memmap.PtrUint32(0x5D4594, 527696)
	mp := memmap.PtrUint32(0x5D4594, 527700)
	*hp = uint32(uint16(Nox_xxx_unitGetHP_4EE780(unit)))
	*mp = uint32(uint16(Nox_xxx_unitGetOldMana_4EEC80(unit)))
	playerResetCall4EFF10(unit)
	players.SetXxx(unit, 1)

	if err := readServerPlayerSave(cf, unit, player.Info()); err != nil {
		for item := unit.InvFirstItem; item != nil; {
			next := item.InvNextItem
			outer.DelayedDelete(item)
			item = next
		}
		players.SetXxx(unit, 0)
		cryptfile.Close()
		return err
	}
	cryptfile.Close()
	playerSyncLevelCall4EF140(unit)
	maximumHP := uint32(uint16(Nox_xxx_unitGetMaxHP_4EE7A0(unit)))
	unitDamageClearCall4EE5E0(unit, int32(maximumHP-*hp))
	maximumMana := uint32(uint16(Nox_xxx_playerGetMaxMana_4EECB0(unit)))
	playerManaSubCall4EEBF0(unit, int32(maximumMana-*mp))
	playerHPInitCall4EE730(unit)
	players.SetXxx(unit, 0)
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

func Nox_xxx_cliPlrInfoLoadFromFile_41A2E0(a1 string, a2 ntype.PlayerInd) int {
	return bool2int(loadServerPlayerSave(a1, int32(a2)) == nil)
}

func Sub_41CAC0(a1 string, data []byte) {
	wire, err := serverPlayerSaveWire(a1)
	if err == nil && len(data) >= len(wire) {
		copy(data, wire)
	}
}
