package opennox

import (
	"encoding/binary"
	"fmt"
	"image"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	gauntletDoorUnlock48EA70         = 0x0f // GAME.EXE 004D6A3E sends the unlocked door's extent.
	gauntletGreenZap48EA70           = 0x10
	gauntletQuestMessage48EA70       = 0x21
	gauntletQuestMessageSize48EA70   = 52
	gauntletQuestMessageKeyEnd48EA70 = 51
)

const gauntletQuestMessageSource48EA70 = `C:\NoxPost\src\Client\Network\cdecode.c`

var gauntletQuestItemKeys48EA70 = [...]string{
	"objcoll.c:NullKey",
	"objcoll.c:SilverKey",
	"objcoll.c:GoldKey",
	"objcoll.c:RubyKey",
	"objcoll.c:SapphireKey",
}

type gauntletPacketHooks48EA70 struct {
	connected    func() bool
	lookupStatic func(code uint16) *client.Drawable
	greenZapType *int
	lookupType   func(string) int
	spawn        func(typ int, pos image.Point) *client.Drawable
	decay        func(dr *client.Drawable, lifetime int)
	loadString   func(key, source string) string
	print        func(text string)
}

// handleGauntletPacketNative48EA70 handles MSG_GAUNTLET branches that retain
// pointers in PE32-sized locals in the legacy decoder. Other subcommands
// deliberately remain in the legacy switch until they are ported.
func handleGauntletPacketNative48EA70(data []byte, hooks gauntletPacketHooks48EA70) (int, bool) {
	if len(data) < 2 {
		return -1, true
	}
	switch data[1] {
	case gauntletDoorUnlock48EA70:
		if len(data) < 4 {
			return -1, true
		}
		if hooks.connected() {
			if dr := hooks.lookupStatic(binary.LittleEndian.Uint16(data[2:4])); dr != nil {
				dr.UnionDoor().LockOverlayState = 0 // GAME.EXE 00493D59 clears only the lock overlay byte.
			}
		}
		return 4, true
	case gauntletGreenZap48EA70:
		if len(data) < 12 {
			return -1, true
		}
		resolvePointSpriteFXTypeNative48EA70(hooks.greenZapType, "GreenZap", hooks.lookupType)
		if !hooks.connected() {
			return 12, true
		}
		if dr := hooks.spawn(*hooks.greenZapType, readProjectileFXPoint(data[6:10])); dr != nil {
			dr.SetGreenZapPayload_492074((*[10]byte)(data[2:]))
			hooks.decay(dr, int(binary.LittleEndian.Uint16(data[10:12])))
		}
		return 12, true
	case gauntletQuestMessage48EA70:
		if len(data) < gauntletQuestMessageSize48EA70 {
			return -1, true
		}
		if hooks.connected() {
			item := int(data[gauntletQuestMessageKeyEnd48EA70])
			if item >= len(gauntletQuestItemKeys48EA70) {
				return -1, true
			}
			itemName := hooks.loadString(gauntletQuestItemKeys48EA70[item], gauntletQuestMessageSource48EA70)
			formatKey := alloc.GoStringS(data[2:gauntletQuestMessageKeyEnd48EA70])
			format := hooks.loadString(formatKey, gauntletQuestMessageSource48EA70)
			hooks.print(fmt.Sprintf(format, itemName))
		}
		return gauntletQuestMessageSize48EA70, true
	default:
		return 0, false
	}
}

func (c *Client) handleGauntletPacketNative48EA70(data []byte) (int, bool) {
	return handleGauntletPacketNative48EA70(data, gauntletPacketHooks48EA70{
		connected:    nox_client_isConnected,
		lookupStatic: func(code uint16) *client.Drawable { return c.Objs.ByNetCodeStatic(int(code)) },
		greenZapType: &c.questGreenZapType_6F989C,
		lookupType:   c.Things.IndByID,
		spawn:        c.LoadAndLinkDrawable_45A360,
		decay:        c.Objs.ScheduleDrawableExpiry_49B950,
		loadString: func(key, source string) string {
			return c.Strings().GetStringInFile(strman.ID(key), source)
		},
		print: printCenteredMessage_445490,
	})
}
