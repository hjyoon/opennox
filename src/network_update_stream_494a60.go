package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netalias"
	"github.com/opennox/opennox/v1/internal/netlist"
)

const (
	updateStreamFramePresent      = 0x80 // GAME.EXE 00494B3C and 00494DF6.
	packedAnimationFacingShift    = 4    // GAME.EXE 00494B91 and 00494DDF.
	packedAnimationFacingMask     = 7    // GAME.EXE 00494B9C and 00494DE2.
	packedAnimationIndexMask      = 0x0F // GAME.EXE 00494E14 and 0048F055.
	drawableFacingCenterIndex     = 4    // The nine-slot animation vector leaves its center out of the wire encoding.
	updateStreamAbsolutePosition  = 0    // GAME.EXE 00494C43 tests the position marker.
	updateStreamCoordinateMaximum = 6000 // GAME.EXE 00494D7B and 00494D92. Inclusive wire range.
	updateStreamAliasLifetime     = 60   // GAME.EXE 00494CCA adds 60 frames for a later record.
)

type updateStreamHooks494A60 struct {
	frame             func() uint32
	lookupAlias       func(byte) netalias.Entry
	reserveAlias      func(code, typeID uint16, now, deadline uint32) (byte, bool)
	sendAlias         func(alias byte, entry netalias.Entry)
	placeDrawable     func(typeID int, netCode uint16, worldX, worldY int) *client.Drawable
	updateCamera      func(x, y int)
	updateSpatialCell func(*client.Drawable)
}

type updateStreamReader494A60 struct {
	data   []byte
	offset int
}

func (r *updateStreamReader494A60) readByte() (byte, bool) {
	if r.offset >= len(r.data) {
		return 0, false
	}
	value := r.data[r.offset]
	r.offset++
	return value, true
}

func (r *updateStreamReader494A60) readUint16() (uint16, bool) {
	if len(r.data)-r.offset < 2 {
		return 0, false
	}
	value := binary.LittleEndian.Uint16(r.data[r.offset:])
	r.offset += 2
	return value, true
}

func (r *updateStreamReader494A60) readInt16() (int, bool) {
	word, ok := r.readUint16()
	return int(int16(word)), ok
}

func reserveUpdateStreamAlias494A60(
	code, typeID uint16,
	now, deadline uint32,
	lookup func(byte) netalias.Entry,
	store func(byte, netalias.Entry),
) (byte, bool) {
	alias := netalias.FindAvailable(int32(code), int32(typeID), now, lookup)
	if alias == netalias.NoAlias {
		return alias, false
	}
	store(alias, netalias.Entry{Code: code, TypeID: typeID, Deadline: deadline})
	return alias, true
}

func readUpdateStreamAlias494A60(
	r *updateStreamReader494A60,
	hooks updateStreamHooks494A60,
	permanent bool,
) (code, typeID uint16, ok bool) {
	alias, ok := r.readByte()
	if !ok {
		return 0, 0, false
	}
	if alias != netalias.NoAlias {
		entry := hooks.lookupAlias(alias)
		return entry.Code, entry.TypeID, true
	}
	code, ok = r.readUint16()
	if !ok {
		return 0, 0, false
	}
	typeID, ok = r.readUint16()
	if !ok {
		return 0, 0, false
	}
	currentFrame := hooks.frame()
	deadline := currentFrame + updateStreamAliasLifetime
	if permanent {
		deadline = ^uint32(0)
	}
	alias, ok = hooks.reserveAlias(code, typeID, currentFrame, deadline)
	if ok {
		hooks.sendAlias(alias, netalias.Entry{
			Code: code, TypeID: typeID, Deadline: deadline,
		})
	}
	return code, typeID, true
}

func decodeDrawableFacing_494B91(animationControl byte) byte {
	facingIndex := (animationControl >> packedAnimationFacingShift) & packedAnimationFacingMask
	if facingIndex >= drawableFacingCenterIndex {
		facingIndex++
	}
	return facingIndex
}

func applyCameraDrawableUpdate_494B8B(
	drawable *client.Drawable,
	animationControl, frameIndex, animationIndex byte,
	hooks updateStreamHooks494A60,
) {
	drawable.LastNetworkUpdateFrame = hooks.frame()
	drawable.AnimationDirection = decodeDrawableFacing_494B91(animationControl)
	// GAME.EXE 00494BE4 applies the frame after the camera animation changes.
	if drawable.AnimationState != uint32(animationIndex) {
		drawable.AnimationState = uint32(animationIndex)
		drawable.AnimationStartFrame = hooks.frame()
	}
	drawable.SetAnimationFrame_45AB80(int(frameIndex))
}

// GAME.EXE decodes the camera record at 00494A60 and follows it with world
// records at 00494C30. The PE32 file offsets are 0x094A60 and 0x094C30.
func handleUpdateStreamNative494A60(data []byte, hooks updateStreamHooks494A60) int {
	if len(data) < 2 || netmsg.Op(data[0]) != netmsg.MSG_UPDATE_STREAM {
		return 0
	}
	r := updateStreamReader494A60{data: data, offset: 1}
	code, typeID, ok := readUpdateStreamAlias494A60(&r, hooks, true)
	if !ok {
		return 0
	}
	cameraX, ok := r.readUint16()
	if !ok {
		return 0
	}
	cameraY, ok := r.readUint16()
	if !ok {
		return 0
	}
	animationControl, ok := r.readByte()
	if !ok {
		return 0
	}
	var cameraFrameIndex byte
	if animationControl&updateStreamFramePresent != 0 {
		cameraFrameIndex, ok = r.readByte()
		if !ok {
			return 0
		}
	}
	cameraAnimationIndex, ok := r.readByte()
	if !ok {
		return 0
	}
	if code != 0 || typeID != 0 {
		if drawable := hooks.placeDrawable(int(typeID), code, int(cameraX), int(cameraY)); drawable != nil {
			applyCameraDrawableUpdate_494B8B(drawable, animationControl, cameraFrameIndex, cameraAnimationIndex, hooks)
		}
	}
	hooks.updateCamera(int(cameraX), int(cameraY))
	if r.offset >= len(data) {
		return 0
	}

	worldX, worldY := int(cameraX), int(cameraY)
	for {
		if len(data)-r.offset < 3 {
			return 0
		}
		if data[r.offset] == 0 && data[r.offset+1] == 0 && data[r.offset+2] == 0 {
			return r.offset + 3
		}

		absolutePosition := data[r.offset] == updateStreamAbsolutePosition
		if absolutePosition {
			r.offset++
		}
		code, typeID, ok = readUpdateStreamAlias494A60(&r, hooks, false)
		if !ok {
			return 0
		}
		if absolutePosition {
			worldX, ok = r.readInt16()
			if !ok {
				return 0
			}
			worldY, ok = r.readInt16()
			if !ok {
				return 0
			}
		} else {
			deltaX, ok := r.readByte()
			if !ok {
				return 0
			}
			deltaY, ok := r.readByte()
			if !ok {
				return 0
			}
			worldX += int(int8(deltaX))
			worldY += int(int8(deltaY))
		}
		if worldX < 0 || worldX > updateStreamCoordinateMaximum || worldY < 0 || worldY > updateStreamCoordinateMaximum {
			return r.offset
		}

		drawable := hooks.placeDrawable(int(typeID), code, worldX, worldY)
		if drawable == nil {
			return r.offset
		}
		// GAME.EXE 00494E62 uses the placed position as the next delta base.
		if !drawable.Class().Has(object.ClassComplex) {
			drawable.LastNetworkUpdateFrame = hooks.frame()
			hooks.updateSpatialCell(drawable)
			worldX, worldY = drawable.WorldPosition.X, drawable.WorldPosition.Y
			continue
		}

		animationControl, ok := r.readByte()
		if !ok {
			return 0
		}
		var frameIndex byte
		hasFrameIndex := animationControl&updateStreamFramePresent != 0
		if hasFrameIndex {
			frameIndex, ok = r.readByte()
			if !ok {
				return 0
			}
		}
		animationIndex := animationControl & packedAnimationIndexMask
		if drawable.Class().Has(object.ClassPlayer) {
			animationIndex, ok = r.readByte()
			if !ok {
				return 0
			}
		}
		drawable.LastNetworkUpdateFrame = hooks.frame()
		drawable.AnimationDirection = decodeDrawableFacing_494B91(animationControl)
		// GAME.EXE 00494E02 applies the frame before updating the world animation index.
		if hasFrameIndex {
			drawable.SetAnimationFrame_45AB80(int(frameIndex))
		}
		if drawable.AnimationState != uint32(animationIndex) {
			drawable.AnimationState = uint32(animationIndex)
			drawable.AnimationStartFrame = hooks.frame()
		}
		worldX, worldY = drawable.WorldPosition.X, drawable.WorldPosition.Y
	}
}

// GAME.EXE 00494B16 and 00494B1D read the code and type from the PE32 alias table.
const clientObjectAliasTableOffset_6F8D58 = 0x6F8D58 - 0x5D4594

func updateStreamRuntimeAliasTable494A60() netalias.Table {
	return memmap.Slice(0x5D4594, clientObjectAliasTableOffset_6F8D58)[:netalias.TableSize]
}

func (c *Client) handleUpdateStreamPacketNative494A60(ind ntype.PlayerInd, data []byte) int {
	table := updateStreamRuntimeAliasTable494A60()
	return handleUpdateStreamNative494A60(data, updateStreamHooks494A60{
		frame:       c.Server.Frame,
		lookupAlias: table.Lookup,
		reserveAlias: func(code, typeID uint16, now, deadline uint32) (byte, bool) {
			return reserveUpdateStreamAlias494A60(code, typeID, now, deadline, table.Lookup, table.Store)
		},
		sendAlias: func(alias byte, entry netalias.Entry) {
			var packet [10]byte
			packet[0] = byte(netmsg.MSG_NEW_ALIAS)
			packet[1] = alias
			entry.PutRecord(packet[2:])
			c.srv.NetList.AddToMsgListCli(ind, netlist.Kind0, packet[:])
		},
		placeDrawable:     c.CreateNetworkDrawable_48E970,
		updateCamera:      updateCameraCenter_435600,
		updateSpatialCell: c.Objs.UpdateDrawableSpatialCell_49AA00,
	})
}
