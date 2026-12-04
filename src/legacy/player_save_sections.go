package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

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
