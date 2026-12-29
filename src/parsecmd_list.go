package opennox

import (
	"context"
	"slices"
	"unicode/utf16"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	noxCmdList.Register(&console.Command{
		Token:  "staffs",
		HelpID: "liststaffshelp",
		Flags:  console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return cmdListEquipmentTypes(c, object.ClassWand)
		},
	})
	noxCmdList.Register(&console.Command{
		Token:  "armor",
		HelpID: "listarmorhelp",
		Flags:  console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return cmdListEquipmentTypes(c, object.ClassArmor)
		},
	})
	noxCmdList.Register(&console.Command{
		Token:  "weapons",
		HelpID: "listweaponshelp",
		Flags:  console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return cmdListEquipmentTypes(c, object.ClassWeapon)
		},
	})
	noxCmdList.Register(&console.Command{
		Token:  "food",
		HelpID: "listfoodhelp",
		Help:   "list food: List all food items.",
		Flags:  console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return cmdListObjectsWithClass(c, object.ClassFood)
		},
	})
	noxCmdList.Register(&console.Command{
		Token:  "monsters",
		HelpID: "listmonstershelp",
		Help:   "list monsters: List all monsters.",
		Flags:  console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			return cmdListObjectsWithClass(c, object.ClassMonster)
		},
	})
}

func cmdListObjectsWithClass(c *console.Console, class object.Class) bool {
	for _, typ := range noxServer.Types.List() {
		if typ.Class().Has(class) {
			c.Printf(console.ColorRed, "%d\t%s", typ.Ind(), typ.ID())
		}
	}
	return true
}

// cmdListEquipmentTypes implements the shared listing in GAME.EXE
// 00441050 (weapons), 00441130 (armor), and 004412E0 (staffs).
func cmdListEquipmentTypes(c *console.Console, class object.Class) bool {
	s := noxServer
	if s == nil {
		return true
	}
	const source = "ParseCmd.c"
	allowed := utf16.Encode([]rune(s.OriginalLocalizedText_40F1D0("allowed", source)))
	disallowed := utf16.Encode([]rune(s.OriginalLocalizedText_40F1D0("disallowed", source)))
	var text [512]uint16
	items := s.Types.List()
	// 004E2ECA inserts new types at the head of the original list.
	for i := len(items) - 1; i >= 0; i-- {
		typ := items[i]
		if !typ.Class().Has(class) {
			continue
		}
		title, found := consoleEquipmentTypeTitle(s, class, typ.ID())
		if !found {
			continue
		}
		state := disallowed
		if typ.Allowed() {
			state = allowed
		}
		format := s.OriginalLocalizedText_40F1D0("itemdisplay", source)
		legacy.FormatWideStringNotice_40202F(text[:], format, utf16.Encode([]rune(title)), state)
		c.Print(console.ColorRed, legacy.GoWStringSlice(text[:slices.Index(text[:], 0)]))
	}
	return true
}

func consoleEquipmentTypeTitle(s *Server, class object.Class, thingID string) (string, bool) {
	if class == object.ClassArmor {
		return legacy.ArmorTitleForEquipBit_415E80(s.Armor.ArmorEquipBitForThingID_415DF0(thingID))
	}
	return legacy.WeaponTitleForEquipBit_4159F0(s.Weapons.WeaponEquipBitForThingID_415910(thingID))
}
