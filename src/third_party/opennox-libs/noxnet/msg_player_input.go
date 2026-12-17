package noxnet

import (
	"encoding/binary"
	"errors"
	"io"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
)

func init() {
	netmsg.Register(&MsgPlayerInput{}, true)
	netmsg.Register(&MsgMouse{}, false)
}

type MsgPlayerInput struct {
	Inputs []PlayerInput
}

func (*MsgPlayerInput) NetOp() netmsg.Op {
	return netmsg.MSG_PLAYER_INPUT
}

func (m *MsgPlayerInput) EncodeSize() int {
	sz := 1
	for _, v := range m.Inputs {
		sz += 4 + v.EncodeSize()
	}
	return sz
}

func (m *MsgPlayerInput) Encode(data []byte) (int, error) {
	sz := m.EncodeSize()
	if len(data) < sz {
		return 0, io.ErrShortBuffer
	}
	psz := sz - 1
	if psz > 0xff {
		return 0, errors.New("too many inputs for one packet")
	}
	data[0] = byte(psz)
	i := 1
	for _, v := range m.Inputs {
		binary.LittleEndian.PutUint32(data[i:], uint32(v.CtrlCode()))
		i += 4
		n, err := v.Encode(data[i:])
		if err != nil {
			return 0, err
		}
		i += n
	}
	return sz, nil
}

func (m *MsgPlayerInput) Decode(data []byte) (int, error) {
	if len(data) < 1 {
		return 0, io.ErrUnexpectedEOF
	}
	psz := int(data[0])
	if len(data)-1 < psz {
		return 0, io.ErrUnexpectedEOF
	}
	data = data[1 : 1+psz]
	var inputs []PlayerInput
	for len(data) > 0 {
		code := CtrlCode(data[0])
		if len(data) < 4 {
			return 0, io.ErrUnexpectedEOF
		}
		data = data[4:]
		var inp PlayerInput
		switch code.DataSize() {
		case 0:
			inp = &PlayerInput0{Code: code}
		case 1:
			inp = &PlayerInput1{Code: code}
		case 4:
			inp = &PlayerInput4{Code: code}
		default:
			return 0, errors.New("unsupported input encoding")
		}
		n, err := inp.Decode(data)
		if err != nil {
			return 0, err
		}
		data = data[n:]
		inputs = append(inputs, inp)
	}
	m.Inputs = inputs
	return 1 + psz, nil
}

type MsgMouse struct {
	X, Y uint16
}

func (*MsgMouse) NetOp() netmsg.Op {
	return netmsg.MSG_MOUSE
}

func (*MsgMouse) EncodeSize() int {
	return 4
}

func (m *MsgMouse) Encode(data []byte) (int, error) {
	if len(data) < 4 {
		return 0, io.ErrShortBuffer
	}
	binary.LittleEndian.PutUint16(data[0:2], m.X)
	binary.LittleEndian.PutUint16(data[2:4], m.Y)
	return 4, nil
}

func (m *MsgMouse) Decode(data []byte) (int, error) {
	if len(data) < 4 {
		return 0, io.ErrUnexpectedEOF
	}
	m.X = binary.LittleEndian.Uint16(data[0:2])
	m.Y = binary.LittleEndian.Uint16(data[2:4])
	return 4, nil
}

type PlayerInput interface {
	CtrlCode() CtrlCode
	binenc.Encoded
}

type PlayerInput0 struct {
	Code CtrlCode
}

func (p *PlayerInput0) CtrlCode() CtrlCode {
	return p.Code
}

func (*PlayerInput0) EncodeSize() int {
	return 0
}

func (*PlayerInput0) Encode(data []byte) (int, error) {
	return 0, nil
}

func (*PlayerInput0) Decode(data []byte) (int, error) {
	return 0, nil
}

type PlayerInput1 struct {
	Code CtrlCode
	Val  byte
}

func (p *PlayerInput1) CtrlCode() CtrlCode {
	return p.Code
}

func (*PlayerInput1) EncodeSize() int {
	return 1
}

func (p *PlayerInput1) Encode(data []byte) (int, error) {
	if len(data) < 1 {
		return 0, io.ErrShortBuffer
	}
	data[0] = p.Val
	return 1, nil
}

func (p *PlayerInput1) Decode(data []byte) (int, error) {
	if len(data) < 1 {
		return 0, io.ErrUnexpectedEOF
	}
	p.Val = data[0]
	return 1, nil
}

type PlayerInput4 struct {
	Code CtrlCode
	Val  uint32
}

func (p *PlayerInput4) CtrlCode() CtrlCode {
	return p.Code
}

func (*PlayerInput4) EncodeSize() int {
	return 4
}

func (p *PlayerInput4) Encode(data []byte) (int, error) {
	if len(data) < 4 {
		return 0, io.ErrShortBuffer
	}
	binary.LittleEndian.PutUint32(data[0:4], p.Val)
	return 4, nil
}

func (p *PlayerInput4) Decode(data []byte) (int, error) {
	if len(data) < 4 {
		return 0, io.ErrUnexpectedEOF
	}
	p.Val = binary.LittleEndian.Uint32(data[0:4])
	return 4, nil
}

const (
	CCOrientation            = CtrlCode(player.CCOrientation)
	CCMoveForward            = CtrlCode(player.CCMoveForward)
	CCMoveBackward           = CtrlCode(player.CCMoveBackward)
	CCMoveLeft               = CtrlCode(player.CCMoveLeft)
	CCMoveRight              = CtrlCode(player.CCMoveRight)
	CCAction                 = CtrlCode(player.CCAction)
	CCJump                   = CtrlCode(player.CCJump)
	CCChat                   = CtrlCode(player.CCChat)
	CCTeamChat               = CtrlCode(player.CCTeamChat)
	CCReadSpellbook          = CtrlCode(player.CCReadSpellbook)
	CCToggleConsole          = CtrlCode(player.CCToggleConsole)
	CCIncreaseWindowSize     = CtrlCode(player.CCIncreaseWindowSize)
	CCDecreaseWindowSize     = CtrlCode(player.CCDecreaseWindowSize)
	CCIncreaseGamma          = CtrlCode(player.CCIncreaseGamma)
	CCDecreaseGamma          = CtrlCode(player.CCDecreaseGamma)
	CCQuit                   = CtrlCode(player.CCQuit)
	CCQuitMenu               = CtrlCode(player.CCQuitMenu)
	CCReadMap                = CtrlCode(player.CCReadMap)
	CCInventory              = CtrlCode(player.CCInventory)
	CCSpellGestureUp         = CtrlCode(player.CCSpellGestureUp)
	CCSpellGestureDown       = CtrlCode(player.CCSpellGestureDown)
	CCSpellGestureLeft       = CtrlCode(player.CCSpellGestureLeft)
	CCSpellGestureRight      = CtrlCode(player.CCSpellGestureRight)
	CCSpellGestureUpperRight = CtrlCode(player.CCSpellGestureUpperRight)
	CCSpellGestureUpperLeft  = CtrlCode(player.CCSpellGestureUpperLeft)
	CCSpellGestureLowerRight = CtrlCode(player.CCSpellGestureLowerRight)
	CCSpellGestureLowerLeft  = CtrlCode(player.CCSpellGestureLowerLeft)
	CCSpellPatternEnd        = CtrlCode(player.CCSpellPatternEnd)
	CCCastQueuedSpell        = CtrlCode(player.CCCastQueuedSpell)
	CCCastMostRecentSpell    = CtrlCode(player.CCCastMostRecentSpell)
	CCCastSpell1             = CtrlCode(player.CCCastSpell1)
	CCCastSpell2             = CtrlCode(player.CCCastSpell2)
	CCCastSpell3             = CtrlCode(player.CCCastSpell3)
	CCCastSpell4             = CtrlCode(player.CCCastSpell4)
	CCCastSpell5             = CtrlCode(player.CCCastSpell5)
	CCMapZoomIn              = CtrlCode(player.CCMapZoomIn)
	CCMapZoomOut             = CtrlCode(player.CCMapZoomOut)
	CCNextWeapon             = CtrlCode(player.CCNextWeapon)
	CCQuickHealthPotion      = CtrlCode(player.CCQuickHealthPotion)
	CCQuickManaPotion        = CtrlCode(player.CCQuickManaPotion)
	CCQuickCurePoisonPotion  = CtrlCode(player.CCQuickCurePoisonPotion)
	CCNextSpellSet           = CtrlCode(player.CCNextSpellSet)
	CCPreviousSpellSet       = CtrlCode(player.CCPreviousSpellSet)
	CCSelectSpellSet         = CtrlCode(player.CCSelectSpellSet)
	CCBuildTrap              = CtrlCode(player.CCBuildTrap)
	CCServerOptions          = CtrlCode(player.CCServerOptions)
	CCTaunt                  = CtrlCode(player.CCTaunt)
	CCLaugh                  = CtrlCode(player.CCLaugh)
	CCPoint                  = CtrlCode(player.CCPoint)
	CCInvertSpellTarget      = CtrlCode(player.CCInvertSpellTarget)
	CCToggleRank             = CtrlCode(player.CCToggleRank)
	CCToggleNetstat          = CtrlCode(player.CCToggleNetstat)
	CCToggleGUI              = CtrlCode(player.CCToggleGUI)
	CCAutoSave               = CtrlCode(player.CCAutoSave)
	CCAutoLoad               = CtrlCode(player.CCAutoLoad)
	CCScreenShot             = CtrlCode(player.CCScreenShot)
)

type CtrlCode byte

func (code CtrlCode) String() string {
	return player.CtrlCode(code).String()
}

func (code CtrlCode) DataSize() int {
	return player.CtrlCode(code).DataSize()
}
