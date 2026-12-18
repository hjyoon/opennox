package opennox

import (
	"context"
	"strings"

	"github.com/opennox/libs/console"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	noxCmdSet.Register(&console.Command{
		Token:  "armor",
		HelpID: "setarmorhelp",
		Flags:  console.Server,
		Func:   noxCmdSetArmor,
	})
	noxCmdSet.Register(&console.Command{
		Token:  "staff",
		HelpID: "setstaffhelp",
		Flags:  console.Server | console.Cheat,
		Func:   noxCmdSetStaff,
	})
	noxCmdSet.Register(&console.Command{
		Token:  "weapon",
		HelpID: "setweaponhelp",
		Flags:  console.Server,
		Func:   noxCmdSetWeapon,
	})
}

func noxCmdSetArmor(ctx context.Context, c *console.Console, tokens []string) bool {
	if len(tokens) != 2 {
		return false
	}
	s := noxServer
	id := tokens[0]
	if noxflags.HasGame(noxflags.GameModeChat) {
		str := c.Strings().GetStringInFile("NotInChat", "parsecmd.c")
		c.Printf(console.ColorRed, str, id)
		return true
	}
	t := armorTypeByTitle_415EF0(id)
	if t == nil {
		t = s.ArmorTypeByThingID_415EC0(id)
	}
	if t == nil {
		str := c.Strings().GetStringInFile("invalidarmor", "parsecmd.c")
		c.Printf(console.ColorRed, str, id)
		return false
	}
	switch strings.ToLower(tokens[1]) {
	case "on":
		if s.setEquipmentTypeAllowed(t, true) {
			str := c.Strings().GetStringInFile("armorEnabled", "parsecmd.c")
			c.Printf(console.ColorRed, str, id)
		}
	case "off":
		if s.setEquipmentTypeAllowed(t, false) {
			str := c.Strings().GetStringInFile("armorDisabled", "parsecmd.c")
			c.Printf(console.ColorRed, str, id)
		}
	default:
		return false
	}
	return true
}

func noxCmdSetStaff(ctx context.Context, c *console.Console, tokens []string) bool {
	if len(tokens) != 2 {
		return false
	}
	s := noxServer
	id := tokens[0]
	t := s.Types.ByID(id)
	if t == nil {
		str := c.Strings().GetStringInFile("invalidstaff", "parsecmd.c")
		c.Printf(console.ColorRed, str, id)
		return false
	}
	switch strings.ToLower(tokens[1]) {
	case "on":
		t.SetAllowed(true)
		str := c.Strings().GetStringInFile("staffEnabled", "parsecmd.c")
		c.Printf(console.ColorRed, str, id)
		return true
	case "off":
		t.SetAllowed(false)
		str := c.Strings().GetStringInFile("staffDisabled", "parsecmd.c")
		c.Printf(console.ColorRed, str, id)
		return true
	}
	return false
}

func noxCmdSetWeapon(ctx context.Context, c *console.Console, tokens []string) bool {
	if len(tokens) != 2 {
		return false
	}
	s := noxServer
	id := tokens[0]
	if noxflags.HasGame(noxflags.GameModeChat) {
		str := c.Strings().GetStringInFile("NotInChat", "parsecmd.c")
		c.Printf(console.ColorRed, str, id)
		return true
	}
	action := consoleInputKeyword(c, tokens[1], "on", "off")
	if strings.ToLower(id) == "respawn" {
		if action != "on" && action != "off" {
			return false
		}
		// GAME.EXE 00442D08 and 00442D44 both set the flag and echo the input token.
		legacy.EnableServerRuleFlags_409E70(legacy.ServerRuleItemRespawn)
		str := c.Strings().GetStringInFile("weaponsrespawn", "parsecmd.c")
		c.Printf(console.ColorRed, str, tokens[1])
		legacy.RefreshServerGeneralOptions_4AD840()
		return true
	}
	t := weaponTypeByTitle_415A60(id)
	if t == nil {
		t = s.WeaponTypeByThingID_415A30(id)
	}
	if t == nil {
		str := c.Strings().GetStringInFile("invalidweapon", "parsecmd.c")
		c.Printf(console.ColorRed, str, id)
		return false
	}
	switch action {
	case "on":
		if s.setEquipmentTypeAllowed(t, true) {
			str := c.Strings().GetStringInFile("weaponEnabled", "parsecmd.c")
			c.Printf(console.ColorRed, str, id)
		}
	case "off":
		if s.Weapons.WeaponEquipBitForTypeIndex_415880(t.Ind()) != 1 && s.setEquipmentTypeAllowed(t, false) {
			str := c.Strings().GetStringInFile("weaponDisabled", "parsecmd.c")
			c.Printf(console.ColorRed, str, id)
		}
	default:
		return false
	}
	return true
}

func (s *Server) setEquipmentTypeAllowed(t *server.ObjectType, allowed bool) bool {
	if t.Allowed() == allowed {
		return false
	}
	t.SetAllowed(allowed)
	if !allowed {
		s.deleteAllObjectsOfType(t.Ind())
	}
	legacy.MarkServerSettingsDirty_40A670()
	return true
}

func weaponTypeByTitle_415A60(id string) *server.ObjectType {
	bit := legacy.WeaponEquipBitForTitle_415960(id)
	if bit == 0 {
		return nil
	}
	ind := noxServer.Weapons.WeaponTypeIndexForEquipBit_415840(bit)
	if ind == 0 {
		return nil
	}
	return noxServer.Types.ByInd(ind)
}

func armorTypeByTitle_415EF0(id string) *server.ObjectType {
	bit := legacy.ArmorEquipBitForTitle_415DA0(id)
	if bit == 0 {
		return nil
	}
	ind := noxServer.Armor.ArmorTypeIndexForEquipBit_415CD0(bit)
	if ind == 0 {
		return nil
	}
	return noxServer.Types.ByInd(ind)
}
