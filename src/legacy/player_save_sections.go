package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func Sub_41A590(cf *cryptfile.CryptFile, u *server.Object, pinfo *server.PlayerInfo) error {
	old := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(old)
	if cf != nil && !cf.ReadOnly() {
		return playerAttribWriteNative41A590(cf, u, pinfo)
	}
	return playerAttribReadRuntime41A590(cf, u, pinfo)
}

func Sub_41AA30(cf *cryptfile.CryptFile, u *server.Object, pinfo *server.PlayerInfo) error {
	old := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(old)
	if cf != nil && !cf.ReadOnly() {
		return playerStatusWriteNative41AA30(cf, u, pinfo)
	}
	return playerStatusReadRuntime41AA30(cf, u)
}

func Sub_41AC30(cf *cryptfile.CryptFile, u *server.Object, pinfo *server.PlayerInfo) error {
	old := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(old)
	if cf != nil && !cf.ReadOnly() {
		return playerInventoryWriteNative41AC30(cf, u, pinfo)
	}
	return playerInventoryReadRuntime41AC30(cf, u)
}

func Nox_xxx_guiFieldbook_41B420(cf *cryptfile.CryptFile, u *server.Object, pinfo *server.PlayerInfo) error {
	old := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(old)
	if cf != nil && !cf.ReadOnly() {
		return playerFieldbookWriteNative41B420(cf, u, pinfo)
	}
	return playerFieldbookReadRuntime41B420(cf, u)
}

func Nox_xxx_guiSpellbook_41B660(cf *cryptfile.CryptFile, u *server.Object, pinfo *server.PlayerInfo) error {
	old := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(old)
	if cf != nil && !cf.ReadOnly() {
		return playerSpellbookWriteNative41B660(cf, u, pinfo)
	}
	return playerSpellbookReadRuntime41B660(cf, u)
}

func Nox_xxx_guiEnchantment_41B9C0(cf *cryptfile.CryptFile, u *server.Object, pinfo *server.PlayerInfo) error {
	old := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(old)
	if cf != nil && !cf.ReadOnly() {
		return playerEnchantmentWriteNative41B9C0(cf, u, pinfo)
	}
	return playerEnchantmentReadRuntime41B9C0(cf, u)
}

func Sub_41BEC0(cf *cryptfile.CryptFile, u *server.Object, pinfo *server.PlayerInfo) error {
	old := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(old)
	if cf != nil && !cf.ReadOnly() {
		return playerJournalWriteNative41BEC0(cf, u, pinfo)
	}
	return playerJournalReadRuntime41BEC0(cf, u)
}

func Sub_41C080(cf *cryptfile.CryptFile, u *server.Object, pinfo *server.PlayerInfo) error {
	old := cryptfile.Global()
	cryptfile.SetGlobal(cf)
	defer cryptfile.SetGlobal(old)
	if cf != nil && !cf.ReadOnly() {
		return playerGameWriteNative41C080(cf, u, pinfo)
	}
	return playerGameReadRuntime41C080(cf, u)
}
