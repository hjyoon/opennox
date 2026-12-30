package legacy

import (
	"errors"
	"io"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type serverSaveTransfer func(*cryptfile.CryptFile, *server.Object, *server.PlayerInfo) error

type serverSaveSection struct {
	id    uint32
	name  string
	read  serverSaveTransfer
	write serverSaveTransfer
}

// GAME.EXE 00594A08, PE32 file offset 0x194A08. The server writes these
// sections in table order and recognizes the same IDs when reading saves.
var serverSaveSections = [...]serverSaveSection{
	{2, "Attrib Data", playerAttribReadRuntime41A590, TransferSaveAttributes_41A590},
	{3, "Status Data", func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerStatusReadRuntime41AA30(cf, unit)
	}, TransferSaveStatus_41AA30},
	{4, "Inventory Data", func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerInventoryReadRuntime41AC30(cf, unit)
	}, TransferSaveInventory_41AC30},
	{8, "FieldGuide Data", func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerFieldbookReadRuntime41B420(cf, unit)
	}, TransferSaveCreatureGuide_41B420},
	{5, "Spellbook Data", func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerSpellbookReadRuntime41B660(cf, unit)
	}, TransferSaveSpellbook_41B660},
	{6, "Enchantment Data", func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerEnchantmentReadRuntime41B9C0(cf, unit)
	}, TransferSaveEnchantments_41B9C0},
	{9, "Journal Data", func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerJournalReadRuntime41BEC0(cf, unit)
	}, TransferSaveJournal_41BEC0},
	{10, "Game Data", func(cf *cryptfile.CryptFile, unit *server.Object, _ *server.PlayerInfo) error {
		return playerGameReadRuntime41C080(cf, unit)
	}, TransferSaveGameData_41C080},
	{11, "PAD_DATA", func(cf *cryptfile.CryptFile, _ *server.Object, _ *server.PlayerInfo) error {
		if alignPlayerSaveSection_41C200(cf) == 0 {
			return io.ErrUnexpectedEOF
		}
		return nil
	}, func(cf *cryptfile.CryptFile, _ *server.Object, _ *server.PlayerInfo) error {
		if alignPlayerSaveSection_41C200(cf) == 0 {
			return errors.New("alignment failed")
		}
		return nil
	}},
}

func alignPlayerSaveSection_41C200(cf *cryptfile.CryptFile) int32 {
	return int32(cf.ReadWriteAlign())
}

func findServerSaveSection(id uint32) *serverSaveSection {
	for i := range serverSaveSections {
		section := &serverSaveSections[i]
		if section.id == id {
			return section
		}
	}
	return nil
}

// WriteServerPlayerSaveSections_41A1BE writes the server sections. The
// append pass writes the terminator. GAME.EXE PE32 file offset 0x1A1BE.
func WriteServerPlayerSaveSections_41A1BE(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) (string, error) {
	for _, section := range serverSaveSections {
		cf.WriteU32(section.id)
		cf.SectionStart()
		err := section.write(cf, unit, info)
		cf.SectionEnd()
		if err != nil {
			return section.name, err
		}
	}
	return "", nil
}

func TransferSaveAttributes_41A590(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	previousFile := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(previousFile)
	if cf != nil && !cf.ReadOnly() {
		return playerAttribWriteNative41A590(cf, unit, info)
	}
	return playerAttribReadRuntime41A590(cf, unit, info)
}

func TransferSaveStatus_41AA30(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	previousFile := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(previousFile)
	if cf != nil && !cf.ReadOnly() {
		return playerStatusWriteNative41AA30(cf, unit, info)
	}
	return playerStatusReadRuntime41AA30(cf, unit)
}

func TransferSaveInventory_41AC30(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	previousFile := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(previousFile)
	if cf != nil && !cf.ReadOnly() {
		return playerInventoryWriteNative41AC30(cf, unit, info)
	}
	return playerInventoryReadRuntime41AC30(cf, unit)
}

func TransferSaveCreatureGuide_41B420(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	previousFile := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(previousFile)
	if cf != nil && !cf.ReadOnly() {
		return playerFieldbookWriteNative41B420(cf, unit, info)
	}
	return playerFieldbookReadRuntime41B420(cf, unit)
}

func TransferSaveSpellbook_41B660(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	previousFile := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(previousFile)
	if cf != nil && !cf.ReadOnly() {
		return playerSpellbookWriteNative41B660(cf, unit, info)
	}
	return playerSpellbookReadRuntime41B660(cf, unit)
}

func TransferSaveEnchantments_41B9C0(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	previousFile := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(previousFile)
	if cf != nil && !cf.ReadOnly() {
		return playerEnchantmentWriteNative41B9C0(cf, unit, info)
	}
	return playerEnchantmentReadRuntime41B9C0(cf, unit)
}

func TransferSaveJournal_41BEC0(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	previousFile := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(previousFile)
	if cf != nil && !cf.ReadOnly() {
		return playerJournalWriteNative41BEC0(cf, unit, info)
	}
	return playerJournalReadRuntime41BEC0(cf, unit)
}

func TransferSaveGameData_41C080(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	previousFile := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(previousFile)
	if cf != nil && !cf.ReadOnly() {
		return playerGameWriteNative41C080(cf, unit, info)
	}
	return playerGameReadRuntime41C080(cf, unit)
}
