package legacy

/*
#include "GAME1.h"
#include "GAME4_1.h"
#include "vote_5066d0.h"
*/
import "C"
import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

const wallDefNativeSize = 12332 + 2881*(cgoABIPointerSize-4)

var _ = [1]struct{}{}[wallDefNativeSize-unsafe.Sizeof(server.WallDef{})]

//export nox_xxx_wall_42A6C0
func nox_xxx_wall_42A6C0(first, second C.uchar) C.uchar {
	return C.uchar(WallMergeDirections(byte(first), byte(second)))
}

func asWallP(wallPtr unsafe.Pointer) *server.Wall {
	return (*server.Wall)(wallPtr)
}

//export nox_server_getWallAtGrid_410580
func nox_server_getWallAtGrid_410580(gridX32, gridY32 int32) unsafe.Pointer {
	gridX := int(gridX32)
	gridY := int(gridY32)
	return GetServer().S().Walls.GetWallAtGrid(image.Pt(gridX, gridY)).C()
}

//export nox_xxx_wall_4105E0
func nox_xxx_wall_4105E0(gridX32, gridY32 int32) unsafe.Pointer {
	gridX := int(gridX32)
	gridY := int(gridY32)
	return GetServer().S().Walls.GetWallAtGridIncludingDoors_4105E0(image.Pt(gridX, gridY)).C()
}

//export nox_xxx_wallCreateAt_410250
func nox_xxx_wallCreateAt_410250(gridX32, gridY32 int32) unsafe.Pointer {
	gridX := int(gridX32)
	gridY := int(gridY32)
	return GetServer().S().Walls.CreateAtGrid(image.Pt(gridX, gridY)).C()
}

//export nox_server_wallAttachDoor
func nox_server_wallAttachDoor(wallPtr unsafe.Pointer, obj *nox_object_t) unsafe.Pointer {
	if wallPtr == nil {
		return nil
	}
	asWallP(wallPtr).AttachDoor(asObjectS(obj))
	return wallPtr
}

//export nox_server_wallAttachSecret
func nox_server_wallAttachSecret(wallPtr, secretPtr unsafe.Pointer, replicationID C.ushort) unsafe.Pointer {
	if wallPtr == nil || secretPtr == nil {
		return nil
	}
	wallTile := asWallP(wallPtr)
	secret := (*server.SecretWall)(secretPtr)
	secret.Wall = wallTile
	wallTile.AttachSecret(secret, uint16(replicationID))
	return wallPtr
}

//export nox_server_wallData
func nox_server_wallData(wallPtr unsafe.Pointer) unsafe.Pointer {
	if wallPtr == nil {
		return nil
	}
	return asWallP(wallPtr).ServerAttachment
}

//export nox_client_wallData
func nox_client_wallData(wallPtr unsafe.Pointer) unsafe.Pointer {
	if wallPtr == nil {
		return nil
	}
	return asWallP(wallPtr).ClientDoorDrawable
}

func wallServerDataExportCall(wallPtr unsafe.Pointer) unsafe.Pointer {
	return C.nox_server_wallData(wallPtr)
}

func wallClientDataExportCall(wallPtr unsafe.Pointer) unsafe.Pointer {
	return C.nox_client_wallData(wallPtr)
}

//export nox_server_wallSetData
func nox_server_wallSetData(wallPtr, data unsafe.Pointer) {
	if wallPtr == nil {
		return
	}
	asWallP(wallPtr).SetData(data)
}

//export nox_client_wallAttachDoor
func nox_client_wallAttachDoor(wallPtr, drawable unsafe.Pointer, tile C.uchar) unsafe.Pointer {
	if wallPtr == nil {
		return nil
	}
	asWallP(wallPtr).AttachClientDoor(drawable, byte(tile))
	return wallPtr
}

//export nox_xxx_mapDelWallAtPt_410430
func nox_xxx_mapDelWallAtPt_410430(gridX32, gridY32 int32) {
	gridX := int(gridX32)
	gridY := int(gridY32)
	GetServer().S().Walls.DeleteAtGrid(image.Pt(gridX, gridY))
}

//export sub_4106A0
func sub_4106A0(gridY32 int32) unsafe.Pointer {
	gridY := int(gridY32)
	return GetServer().S().Walls.IndexByY(gridY).C()
}

//export nox_server_wallNextByY_4106B0
func nox_server_wallNextByY_4106B0(wallPtr unsafe.Pointer) unsafe.Pointer {
	if wallPtr == nil {
		return nil
	}
	return asWallP(wallPtr).NextInRow.C()
}

//export nox_xxx_wallForeachFn_410640
func nox_xxx_wallForeachFn_410640(callback unsafe.Pointer, callbackData unsafe.Pointer) {
	GetServer().S().Walls.EachMapWall_410640(func(wallTile *server.Wall) bool {
		ccall.CallVoidPtr2(callback, wallTile.C(), callbackData)
		return true
	})
}

//export nox_xxx_mapCountWallsMB_51DEA0
func nox_xxx_mapCountWallsMB_51DEA0(wallPtr, _ unsafe.Pointer) {
	includeWallInSavedMapOrigin_51DEA0(
		asWallP(wallPtr),
		memmap.PtrUint32(0x5D4594, savedMapMinimumWallXOffset_833968),
		memmap.PtrUint32(0x5D4594, savedMapMinimumWallYOffset_83396C),
	)
}

//export sub_42A0F0
func sub_42A0F0(wallPtr, _ unsafe.Pointer) {
	includeWallInMapBounds_42A0F0(
		asWallP(wallPtr),
		memmap.PtrUint32(0x5D4594, mapWallMinXOffset_689584),
		(*uint32)(unsafe.Pointer(&legacyAddressableWords.mapWallMaxX_689580)),
		memmap.PtrUint32(0x5D4594, mapWallMinYOffset_68958C),
		(*uint32)(unsafe.Pointer(&legacyAddressableWords.mapWallMaxY_689588)),
	)
}

//export sub_57B500
func sub_57B500(gridX32, gridY32 int32, flags C.char) C.char {
	gridX := int(gridX32)
	gridY := int(gridY32)
	return C.char(GetServer().S().WallDirectionAt_57B500(image.Pt(gridX, gridY), byte(int8(flags))))
}

//export sub_4D72C0
func sub_4D72C0() C.int {
	return C.int(int32(GetServer().S().Doors.QuestSilverKeySharingWord_4D72C0()))
}

//export sub_4D72B0
func sub_4D72B0(sharingWord C.int) {
	GetServer().S().Doors.SetQuestSilverKeySharingWord_4D72B0(uint32(sharingWord))
}

//export nox_xxx_wallFlags
func nox_xxx_wallFlags(definitionIndex32 int32) uint32 {
	definitionIndex := int(definitionIndex32)
	return GetServer().S().Walls.DefByInd(definitionIndex).Flags
}

//export nox_xxx_getWallSprite_46A3B0
func nox_xxx_getWallSprite_46A3B0(definitionIndex32 int32, direction32 int32, variation32 int32, variant32 int32) unsafe.Pointer {
	definitionIndex := int(definitionIndex32)
	direction := int(direction32)
	variation := int(variation32)
	variant := int(variant32)
	return GetServer().S().Walls.DefByInd(definitionIndex).Sprite(direction, variation, variant)
}

//export nox_xxx_getWallDrawOffset_46A3F0
func nox_xxx_getWallDrawOffset_46A3F0(definitionIndex32 int32, direction32 int32, variation32 int32, variant32 int32, outX, outY *C.int) {
	definitionIndex := int(definitionIndex32)
	direction := int(direction32)
	variation := int(variation32)
	variant := int(variant32)
	drawOffset := GetServer().S().Walls.DefByInd(definitionIndex).DrawOffset(direction, variation, variant)
	*outX = C.int(drawOffset.X)
	*outY = C.int(drawOffset.Y)
}

//export nox_xxx_mapWallMaxVariation_410DD0
func nox_xxx_mapWallMaxVariation_410DD0(definitionIndex32 int32, direction32 int32, variant32 int32) byte {
	definitionIndex := int(definitionIndex32)
	direction := int(direction32)
	variant := int(variant32)
	return GetServer().S().Walls.DefByInd(definitionIndex).Variations(direction, variant)
}

//export nox_xxx_map_410E00
func nox_xxx_map_410E00(definitionIndex32 int32) byte {
	definitionIndex := int(definitionIndex32)
	return GetServer().S().Walls.DefByInd(definitionIndex).VariationPeriod
}

//export nox_xxx_mapWallGetHpByTile_410E20
func nox_xxx_mapWallGetHpByTile_410E20(definitionIndex32 int32) byte {
	definitionIndex := int(definitionIndex32)
	return GetServer().S().Walls.DefByInd(definitionIndex).Health
}

//export nox_xxx_wallFindOpenSound_410EE0
func nox_xxx_wallFindOpenSound_410EE0(definitionIndex32 int32) *C.char {
	definitionIndex := int(definitionIndex32)
	return internCStr(GetServer().S().Walls.DefByInd(definitionIndex).OpenSound())
}

//export nox_xxx_wallFindCloseSound_410F20
func nox_xxx_wallFindCloseSound_410F20(definitionIndex32 int32) *C.char {
	definitionIndex := int(definitionIndex32)
	return internCStr(GetServer().S().Walls.DefByInd(definitionIndex).CloseSound())
}

//export nox_xxx_wallTileByName_410D60
func nox_xxx_wallTileByName_410D60(name *C.char) int32 {
	return int32(GetServer().S().Walls.DefIndByName(GoString(name)))
}

//export sub_526CA0
func sub_526CA0(name *C.char) int32 {
	return int32(SelectMapgenWallDefinition_526CA0(GoString(name)))
}

//export nox_xxx_mapSetWallInGlobalDir0pr1_5004D0
func nox_xxx_mapSetWallInGlobalDir0pr1_5004D0() {
	ApplySavedWallDirections_5004D0()
}

//export nox_xxx_map_5004F0
func nox_xxx_map_5004F0() {
	ApplyMagicWallDirections_5004F0()
}

//export sub_4FF990
func sub_4FF990(recipientMask C.uint) {
	ClearMagicWallRecipientBits_4FF990(uint32(recipientMask))
}

//export sub_5000B0
func sub_5000B0(playerUnit *nox_object_t) int32 {
	return int32(TransferMagicWallSave_5000B0(asObjectS(playerUnit)))
}

//export nox_xxx_mapDamageToWalls_534FC0
func nox_xxx_mapDamageToWalls_534FC0(gridBounds *C.int4, center unsafe.Pointer, radius C.float, damage32, damageType32 int32, source unsafe.Pointer) C.bool {
	if gridBounds == nil || center == nil {
		return false
	}
	damage := int(damage32)
	damageType := int(damageType32)
	bounds := image.Rectangle{
		Min: image.Pt(int(gridBounds.field_0), int(gridBounds.field_4)),
		Max: image.Pt(int(gridBounds.field_8), int(gridBounds.field_C)),
	}
	return C.bool(GetServer().DamageWallsInArea_534FC0(bounds, *(*types.Pointf)(center), float32(radius), damage, object.DamageType(damageType), AsObjectP(source)))
}

//export nox_xxx_damageToMap_534BC0
func nox_xxx_damageToMap_534BC0(gridX32, gridY32, damage32, damageType32 int32, source *nox_object_t) int32 {
	gridX := int(gridX32)
	gridY := int(gridY32)
	damage := int(damage32)
	damageType := int(damageType32)
	return int32(GetServer().DamageWallAt_534BC0(gridX, gridY, damage, object.DamageType(damageType), asObjectS(source)))
}

//export nox_xxx_wallBreackableListAdd_410840
func nox_xxx_wallBreackableListAdd_410840(wallPtr unsafe.Pointer) {
	GetServer().S().Walls.AddBreakable(asWallP(wallPtr))
}

//export nox_xxx_wall_4DF1E0
func nox_xxx_wall_4DF1E0(recipient32 int32) {
	recipient := int(recipient32)
	GetServer().SendWallAndDoorState_4DF1E0(recipient)
}
