package opennox

import (
	"bufio"
	"encoding/binary"
	"image"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/spf13/viper"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// gameExOptionsWindow_10012BD0 corresponds to the window pointer in GameEx.dll.
var gameExOptionsWindow_10012BD0 *gui.Window

var gameex = struct {
	Log        *log.Logger
	configPath string
}{
	Log: log.New("gameex"),
}

func gameexDefaults() {
	viper.SetDefault(configKeyGameExGreatSwordBlock, false)
	viper.SetDefault(configKeyGameExWarWeaponScroll, true)
	viper.SetDefault(configKeyGameExBerserkShieldBlock, false)
}

const (
	configKeyGameExGreatSwordBlock    = "extensions.warrior.greatsword_block"
	configKeyGameExWarWeaponScroll    = "extensions.warrior.weapon_scroll"
	configKeyGameExBerserkShieldBlock = "extensions.warrior.berserk_shield_block"
)

const (
	gameExCycleWeaponOpcode      = 0
	gameExCycleWeaponSoundOpcode = 2
	gameExServerNameReplyOpcode  = 6
	gameExDropTrapOpcode         = 9

	gameExCycleAllClassesFlag = 0x10 // Direction byte at packet +0x08.
)

func gameexLoadConfig() {
	for _, f := range []struct {
		Key  string
		Flag uint32
	}{
		{Key: configKeyGameExGreatSwordBlock, Flag: legacy.GameExGreatSwordWalkingBlock},
		{Key: configKeyGameExWarWeaponScroll, Flag: legacy.GameExWeaponCycle},
		{Key: configKeyGameExBerserkShieldBlock, Flag: legacy.GameExBerserkShieldBlock},
	} {
		if viper.GetBool(f.Key) {
			*legacy.GameExFlagsPtr_98085A() |= f.Flag
		} else {
			*legacy.GameExFlagsPtr_98085A() &^= f.Flag
		}
	}
}

func gameexReadConfig(path string) error {
	defer func() {
		gameexDefaults()
		gameexLoadConfig()
	}()
	path = datapath.Data(path)
	gameex.configPath = path
	f, err := ifs.Open(path)
	if os.IsNotExist(err) {
		gameex.Log.Println("no config file")
		return nil
	} else if err != nil {
		gameex.Log.Println(err)
		return err
	}
	defer f.Close()
	gameex.Log.Println("reading config", path)

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if len(line) == 0 || line[0] == '-' || line[0] == '#' {
			continue
		}
		sub := strings.SplitN(line, "=", 2)
		if len(sub) < 2 {
			gameex.Log.Printf("malformed option: %q", line)
			continue
		}
		key := strings.TrimSpace(sub[0])
		val := strings.TrimSpace(sub[1])
		switch key {
		case "GREAT_SWORD_BLOKING_WALK", "GREAT_SWORD_BLOCKING_WALK":
			if !viper.IsSet(configKeyGameExGreatSwordBlock) {
				v, err := strconv.ParseBool(val)
				if err != nil {
					return err
				}
				viper.Set(configKeyGameExGreatSwordBlock, v)
				writeConfigLater()
			}
		case "MOUSE_KEYBOARD_ROLL":
			if !viper.IsSet(configKeyGameExWarWeaponScroll) {
				v, err := strconv.ParseBool(val)
				if err != nil {
					return err
				}
				viper.Set(configKeyGameExWarWeaponScroll, v)
				writeConfigLater()
			}
		case "BERSERKER_SHIED_BLOCK", "BERSERKER_SHIELD_BLOCK":
			if !viper.IsSet(configKeyGameExBerserkShieldBlock) {
				v, err := strconv.ParseBool(val)
				if err != nil {
					return err
				}
				viper.Set(configKeyGameExBerserkShieldBlock, v)
				writeConfigLater()
			}
		case "EXTENSION_MESSAGES":
			v, err := strconv.ParseBool(val)
			if err != nil {
				return err
			}
			if v {
				*legacy.GameExFlagsPtr_98085A() |= legacy.GameExExtensionMessages
			} else {
				*legacy.GameExFlagsPtr_98085A() &^= legacy.GameExExtensionMessages
			}
		case "PANEL1", "PANEL2", "PANEL3", "PANEL4", "PANEL5", "TRAPKEY", "AUTO_SHIELD":
		default:
			gameex.Log.Printf("unrecognized option: %q", key)
		}
	}
	return sc.Err()
}

// writeGameExPacketHeader_10001AD0 writes the GameEx.dll marker, opcode and optional player code.
func writeGameExPacketHeader_10001AD0(packet []byte, opcode uint16, includePlayerCode bool) {
	binary.LittleEndian.PutUint16(packet, netstr.ExtensionDatagramMarker)
	binary.LittleEndian.PutUint16(packet[2:], opcode)
	if includePlayerCode {
		binary.LittleEndian.PutUint32(packet[4:], uint32(legacy.ClientPlayerNetCode()))
	}
}

// handleGameExPacket_10002680 handles datagrams with the marker read by GameEx.dll at 0x100026F3.
func handleGameExPacket_10002680(conn net.PacketConn, packet []byte, from netip.AddrPort) {
	if len(packet) < 4 {
		return
	}
	opcode := binary.LittleEndian.Uint16(packet[2:])
	payload := packet[4:]
	switch opcode {
	case gameExCycleWeaponOpcode:
		if legacy.GameExFlags_98085A()&legacy.GameExWeaponCycle != 0 {
			if len(payload) < 5 {
				return
			}
			playerCode := binary.LittleEndian.Uint32(payload)
			playerUnit := noxServer.getObjectFromNetCode(int(playerCode))
			if playerUnit == nil || !playerUnit.Class().Has(object.ClassPlayer) || playerUnit.UpdateData == nil {
				return
			}
			controllingPlayer := playerUnit.ControllingPlayer()
			if controllingPlayer == nil {
				return
			}
			direction := payload[4]
			allowAllClasses := direction&gameExCycleAllClassesFlag != 0
			direction &^= gameExCycleAllClassesFlag
			if controllingPlayer.PlayerClass() == player.Warrior || allowAllClasses {
				if legacy.CyclePlayerWeapons_10001EE0(playerUnit, int8(direction)) != 0 {
					var reply [4]byte
					writeGameExPacketHeader_10001AD0(reply[:], gameExCycleWeaponSoundOpcode, false)
					netstr.WriteTo(conn, reply[:], from)
				}
			}
		}
	case gameExCycleWeaponSoundOpcode:
		clientPlaySoundSpecial(sound.SoundNextWeapon, 100)
	case 4:
		if noxflags.HasGame(noxflags.GameHost) {
			if legacy.GameExFlags_98085A()&legacy.GameExExtensionMessages != 0 {
				name := payload[:alloc.StrLenS(payload)]
				playerInfo, free := alloc.Make([]byte{}, 2+len(name)+1)
				defer free()
				copy(playerInfo[2:], name)
				if legacy.LookupGameExPlayerInfo(unsafe.Pointer(&playerInfo[0])) != 0 {
					var reply [22]byte
					writeGameExPacketHeader_10001AD0(reply[:], gameExServerNameReplyOpcode, false)
					alloc.StrCopy(reply[4:], noxServer.getServerName())
					netstr.WriteTo(conn, reply[:], from)
				}
			}
		}
	case 5:
		if legacy.GameExFlags_98085A()&legacy.GameExExtensionMessages != 0 {
			nox_xxx_printCentered_445490(alloc.GoStringS(payload))
			clientPlaySoundSpecial(sound.SoundManaClick, 100)
		}
	case 7:
		nox_xxx_printCentered_445490(alloc.GoStringS(payload))
		clientPlaySoundSpecial(sound.SoundManaClick, 100)
	case 8:
		if noxflags.HasGame(noxflags.GameHost) && legacy.GameExFlags_98085A()&legacy.GameExExtensionMessages != 0 {
			name := payload[:alloc.StrLenS(payload)]
			playerInfo, freeInfo := alloc.Make([]byte{}, 2+len(name)+1)
			defer freeInfo()
			teamOut, freeTeam := alloc.New(unsafe.Pointer(nil))
			defer freeTeam()
			copy(playerInfo[2:], name)
			// TODO: GameEx.dll constructs the opcode 7 reply at 0x10002B23 after a successful lookup.
			legacy.LookupGameExPlayerInfoWithTeam_10001E10(unsafe.Pointer(&playerInfo[0]), teamOut)
		}
	case gameExDropTrapOpcode:
		if legacy.GameExFlags_98085A()&legacy.GameExWeaponCycle != 0 {
			if len(payload) < 4 {
				return
			}
			playerCode := binary.LittleEndian.Uint32(payload)
			playerUnit := noxServer.getObjectFromNetCode(int(playerCode))
			if playerUnit == nil || !playerUnit.Class().Has(object.ClassPlayer) || playerUnit.UpdateData == nil || playerUnit.ControllingPlayer() == nil {
				return
			}
			legacy.DropPlayerTrap_10002030(playerUnit)
		}
	}
}

var gameExOptionLabels = [...][35]uint16{
	{119, 97, 108, 107, 105, 110, 103, 32, 119, 105, 116, 104, 32, 115, 119, 111, 114, 100, 32, 98, 108, 111, 99, 107, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{119, 101, 97, 112, 111, 110, 32, 114, 111, 108, 108, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	{115, 104, 105, 101, 108, 100, 32, 38, 32, 98, 101, 114, 115, 101, 114, 107, 101, 114, 32, 98, 108, 111, 99, 107, 105, 110, 103, 0, 0, 0, 0, 0, 0, 0, 0},
	{101, 120, 116, 101, 110, 115, 105, 111, 110, 32, 109, 101, 115, 115, 97, 103, 101, 115, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
}

func gameexDropTrap() {
	c := noxClient
	if noxflags.HasGame(noxflags.GameLobbySession | noxflags.GameModeCoopTeam) {
		if legacy.ClientChatActive_6D8538() != 0 || c.GUI.Captured() != nil {
			return
		}
		if noxflags.HasGame(noxflags.GameHost) { // checkGameFlags isServer
			playerUnit := noxServer.getObjectFromNetCode(legacy.ClientPlayerNetCode())
			legacy.DropPlayerTrap_10002030(playerUnit)
		} else {
			// TODO: this currently relies on extension packets, which should not be required for this
			//       it can be done the "natural way": find the trap in the client-side data structures
			//       and ask server to drop that item, as the client does when doing the same manually
			buf, freeBuf := alloc.Make([]byte{}, 10)
			defer freeBuf()
			writeGameExPacketHeader_10001AD0(buf, gameExDropTrapOpcode, true)
			c.Conn.SendSelfRaw(buf[:8])
		}
	}
}

func (c *Client) gameexMouseWheel(delta int) {
	// toggles weapons by mouse wheel
	direction := bool2int(delta > 0)
	if !c.GUI.GameexCheck() {
		return
	}
	if legacy.GameExFlags_98085A()&legacy.GameExWeaponCycle == 0 {
		return
	}
	if !noxflags.HasGame(noxflags.GameLobbySession | noxflags.GameModeCoopTeam) {
		return
	}
	if noxflags.HasGame(noxflags.GameHost) {
		if pl := c.srv.Players.Host(); pl != nil && pl.PlayerClass() == player.Warrior && pl.PlayerUnit != nil {
			if legacy.CyclePlayerWeapons_10001EE0(pl.PlayerUnit, int8(direction)) != 0 {
				clientPlaySoundSpecial(sound.SoundNextWeapon, 100)
			}
		}
	} else {
		var buf [10]byte
		writeGameExPacketHeader_10001AD0(buf[:], gameExCycleWeaponOpcode, true)
		buf[8] = byte(direction)
		c.Conn.SendSelfRaw(buf[:9])
	}
}

func gameexOnKeyboardPress(key keybind.Key) {
	c := noxClient
	if legacy.GameExFlags_98085A()&legacy.GameExWeaponCycle != 0 && (key == keybind.KeyLBracket || key == keybind.KeyRBracket) {
		direction := byte(bool2int(key == keybind.KeyLBracket))
		// checks some gameFlags that are yet undiscovered
		if noxflags.HasGame(noxflags.GameLobbySession | noxflags.GameModeCoopTeam) {
			if legacy.ClientChatActive_6D8538() != 0 || noxClient.GUI.Captured() != nil {
				return
			}
			if noxflags.HasGame(noxflags.GameHost) { // isServer
				if unit := noxServer.Players.HostUnit(); unit != nil && legacy.CyclePlayerWeapons_10001EE0(unit, int8(direction)) != 0 {
					clientPlaySoundSpecial(sound.SoundNextWeapon, 100)
				}
			} else {
				buf, freeBuf := alloc.Make([]byte{}, 10)
				defer freeBuf()
				writeGameExPacketHeader_10001AD0(buf, gameExCycleWeaponOpcode, true)
				buf[8] = direction | gameExCycleAllClassesFlag
				c.Conn.SendSelfRaw(buf[:9])
			}
		}
	}
	if key == keybind.KeyF8 { // TODO: should be configurable, or actually just set defaults and remove this window
		if !noxflags.HasGame(noxflags.GameHost) {
			nox_xxx_printCentered_445490("only server can change these options")
			clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100)
			return
		}
		if !noxflags.HasGame(noxflags.GameLobbySession | noxflags.GameModeCoopTeam) {
			return
		}
		clientPlaySoundSpecial(sound.SoundShellClick, 100)
		if gameExOptionsWindow_10012BD0 != nil {
			destroyGameExWindow()
		} else {
			gameExOptionsWindow_10012BD0 = newWindowFromString(noxClient.GUI, gameExOptionsWindowSpec, handleGameExOptionsEvent_100024A0)
			if gameExOptionsWindow_10012BD0 == nil {
				return
			}
			if noxflags.HasGame(noxflags.GameModeCoopTeam) {
				gameExOptionsWindow_10012BD0.ChildByID(1938).Hide()
				extensionMessagesCheckbox := gameExOptionsWindow_10012BD0.ChildByID(1524)
				legacy.Nox_xxx_wnd_46ABB0(extensionMessagesCheckbox, 0)
			}
			gameExOptionsWindow_10012BD0.SetParent(nil)
			optionsList := gameExOptionsWindow_10012BD0.ChildByID(1981)
			for i, entry := range gameExOptionLabels {
				label := alloc.GoString16S(entry[:])
				id := uint(1521 + i)
				optionsList.DispatchWindowMessage(&WindowListAddText{Text: label, ColorIndex: -1})
				checked := legacy.GetFlagValueFromFlagIndex(int(id)-1519)&legacy.GameExFlags_98085A() != 0
				checkbox := gameExOptionsWindow_10012BD0.ChildByID(id)
				checkbox.DrawData().SetStateFlags(0x4, checked)
			}
		}
	}
}

func destroyGameExWindow() {
	gameExOptionsWindow_10012BD0.StackPop()
	gameExOptionsWindow_10012BD0.Destroy()
	gameExOptionsWindow_10012BD0 = nil
}

// handleGameExOptionsEvent_100024A0 handles the option window command IDs from GameEx.dll.
func handleGameExOptionsEvent_100024A0(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case *WindowControlActivated:
		clientPlaySoundSpecial(sound.SoundButtonPress, 100)
		switch ev.Control.ID() {
		case 1937:
			destroyGameExWindow()
		case 1938:
			if !noxflags.HasGame(noxflags.GameModeCoopTeam) {
				legacy.OpenServerPerformanceOptions_4BDFD0()
				legacy.ServerPerformanceWindow_715E00().SetPos(image.Point{X: 200, Y: 100})
			}
		case 1521:
			if legacy.GameExFlags_98085A()&legacy.GameExGreatSwordWalkingBlock != 0 {
				*legacy.GameExFlagsPtr_98085A() &^= legacy.GameExGreatSwordWalkingBlock
			} else {
				*legacy.GameExFlagsPtr_98085A() |= legacy.GameExGreatSwordWalkingBlock
			}
		case 1522:
			if legacy.GameExFlags_98085A()&legacy.GameExWeaponCycle != 0 {
				*legacy.GameExFlagsPtr_98085A() &^= legacy.GameExWeaponCycle
			} else {
				*legacy.GameExFlagsPtr_98085A() |= legacy.GameExWeaponCycle
			}
		case 1523:
			if legacy.GameExFlags_98085A()&legacy.GameExBerserkShieldBlock != 0 {
				*legacy.GameExFlagsPtr_98085A() &^= legacy.GameExBerserkShieldBlock
			} else {
				*legacy.GameExFlagsPtr_98085A() |= legacy.GameExBerserkShieldBlock
			}
		case 1524:
			if legacy.GameExFlags_98085A()&legacy.GameExExtensionMessages != 0 {
				*legacy.GameExFlagsPtr_98085A() &^= legacy.GameExExtensionMessages
			} else {
				*legacy.GameExFlagsPtr_98085A() |= legacy.GameExExtensionMessages
			}
		}
		return nil
	}
	return nil
}

const gameExOptionsWindowSpec = `
ENABLEDCOLOR = TRANSPARENT;
HILITECOLOR = 255 192 192;
DISABLEDCOLOR = 128 128 128;
SELECTEDCOLOR = 255 128 128;
TEXTCOLOR = 255 255 255;
BACKGROUNDCOLOR = 0 0 0;

WINDOW
  1930 50 55 200 150 USER;
  STATUS = ENABLED+ABOVE+BORDER;

  CHILD
	WINDOW
	  1521 8 22 15 10 CHECKBOX (Object allowed);
      STATUS = ENABLED+IMAGE;
	  SELECTEDIMAGE = UICheckBoxLit;
	  HILITEIMAGE = NULL;
	  BACKGROUNDIMAGE = UICheckBox;
	  ENABLEDIMAGE = NULL;
	  DISABLEDIMAGE = UICheckBoxDis;
	  STYLE = MOUSETRACK;
	  TOOLTIP = objlst.wnd:ToggleTT;
	END

	WINDOW
	  1522 8 32 15 10 CHECKBOX (Object allowed);
      STATUS = ENABLED+IMAGE;
	  SELECTEDIMAGE = UICheckBoxLit;
	  HILITEIMAGE = NULL;
	  BACKGROUNDIMAGE = UICheckBox;
	  ENABLEDIMAGE = NULL;
	  DISABLEDIMAGE = UICheckBoxDis;
	  STYLE = MOUSETRACK;
	  TOOLTIP = objlst.wnd:ToggleTT;
	END

	WINDOW
	  1523 8 42 15 10 CHECKBOX (Object allowed);
      STATUS = ENABLED+IMAGE;
	  SELECTEDIMAGE = UICheckBoxLit;
	  HILITEIMAGE = NULL;
	  BACKGROUNDIMAGE = UICheckBox;
	  ENABLEDIMAGE = NULL;
	  DISABLEDIMAGE = UICheckBoxDis;
	  STYLE = MOUSETRACK;
	  TOOLTIP = objlst.wnd:ToggleTT;
	END

	WINDOW
	  1524 8 52 15 10 CHECKBOX (Object allowed);
      STATUS = ENABLED+IMAGE;
	  SELECTEDIMAGE = UICheckBoxLit;
	  HILITEIMAGE = NULL;
	  BACKGROUNDIMAGE = UICheckBox;
	  ENABLEDIMAGE = NULL;
	  DISABLEDIMAGE = UICheckBoxDis;
	  STYLE = MOUSETRACK;
	  TOOLTIP = objlst.wnd:ToggleTT;
	END

        WINDOW
          1937 65 120 70 20 PUSHBUTTON;
          STATUS = ENABLED+IMAGE;
          STYLE = MOUSETRACK+TABSTOP;
	  SELECTEDIMAGE = UIButtonLgLit;
	  HILITEIMAGE = UIButtonLgLit;
	  BACKGROUNDIMAGE = UIButtonLg;
	  ENABLEDIMAGE = NULL;
	  DISABLEDIMAGE = UIButtonLgDis;
          TEXT = WolFind.wnd:Done;
       END

        WINDOW
          1938 115 80 70 20 PUSHBUTTON;
          STATUS = ENABLED+IMAGE;
          STYLE = MOUSETRACK+TABSTOP;
	  SELECTEDIMAGE = UIButtonLgLit;
	  HILITEIMAGE = UIButtonLgLit;
	  BACKGROUNDIMAGE = UIButtonLg;
	  ENABLEDIMAGE = NULL;
	  DISABLEDIMAGE = UIButtonLgDis;
          TEXT = servopts.wnd:Advanced;
       END

        WINDOW
          1981 22 21 150 60 SCROLLLISTBOX
          STATUS = ONE_LINE;
          DISABLEDCOLOR = TRANSPARENT;
          DATA = 26 10 0 1 0 0 1;
          FONT = default;
       END
END
`
