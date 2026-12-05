package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

var basicObjectSendRuntimeNative5187E0 = func() server.BasicObjectSendRuntime5187E0 { return GetServer().BasicObjectSendRuntimeNative5187E0() }

func NetSendPhantomObject5187E0(index int32, unit *server.Object) int32 {
	return server.PhantomObjectSendNative5187E0(index, unit, basicObjectSendRuntimeNative5187E0())
}
func NetSendSimpleObject5188A0(index int32, unit *server.Object) int32 {
	return server.SimpleObjectSendNative5188A0(index, unit, basicObjectSendRuntimeNative5187E0())
}

func Nox_xxx_netSendPhantomPlrMb_5187E0(index int, unit *server.Object) int {
	return int(NetSendPhantomObject5187E0(int32(index), unit))
}

func Nox_xxx_netSendSimpleObj_5188A0(index int, unit *server.Object) int {
	return int(NetSendSimpleObject5188A0(int32(index), unit))
}

var playerObjectSendRuntimeNative518C30 = func() server.PlayerObjectSendRuntime518C30 {
	return GetServer().PlayerObjectSendRuntimeNative518C30()
}

func NetPlayerObjectSend518C30(recipientUnit, reportedUnit *server.Object, useUpdateStream, reportHealthDelta int32) int32 {
	return server.PlayerObjectSendNative518C30(recipientUnit, reportedUnit, useUpdateStream, reportHealthDelta, playerObjectSendRuntimeNative518C30())
}

func PlayerSendHealthDeltaNative4D8760(recipientIndex int32, wireCode uint16, healthDelta int16) {
	netReportHealthDelta4D8760(int(recipientIndex), wireCode, healthDelta)
}

func PlayerSendFloatToIntNative419A70(worldCoordinate float32) int32 {
	return server.X87TruncateSignedDWORD419A70(worldCoordinate)
}

func PlayerSendDirectionNative509E20(facingDirection int32) server.IndexedDirectionVector509E20 {
	var facingVector server.IndexedDirectionVector509E20
	server.IndexedDirection509E20(facingDirection, &facingVector)
	return facingVector
}

var playerAnimFrames4F9F90 = func(action int) (int, int) {
	return GetServer().S().PlayerAnimFrames(action)
}

var spriteUpdateRuntimeNative518AE0 = func() server.SpriteUpdateNativeRuntime518AE0 {
	return server.SpriteUpdateNativeRuntime518AE0{
		UnitCode: func(unit *server.Object) uint32 {
			return uint32(GetServer().S().GetUnitNetCode(unit))
		},
		ReadType: func(index int) uint32 {
			return *memmap.PtrUint32(0x5d4594, uintptr(mapHazardTypeIndicesOffset_81B1B0+4*index))
		},
		ElevatorLink: (*server.Object).ElevatorLinkFor,
		Important: func(player int32, packet [4]byte, _ int32, reliable int32) int32 {
			return enqueueImportantPacket_4E5030(player, unsafe.Pointer(&packet[0]), int32(len(packet)), nil, reliable, server.ImportantPacketSequenced)
		},
		Queue: func(player, kind int32, packet [4]byte) int32 {
			return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(ntype.PlayerInd(player), netlist.Kind(kind), packet[:])))
		},
		Special: func(recipient, unit *server.Object) int32 {
			return int32(bool2int(GetServer().NetUpdateObjectSpecialNative527E50(recipient, unit)))
		},
	}
}

func NetSpriteUpdate518AE0(recipient *server.Object, player int32, unit *server.Object) int32 {
	return server.SpriteUpdateNative518AE0(recipient, player, unit, spriteUpdateRuntimeNative518AE0())
}
