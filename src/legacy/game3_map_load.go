package legacy

import (
	"encoding/binary"
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// Stream fields remain PE32 BYTE/WORD/DWORD, independently of native object
// and modifier pointer widths. Hooks expose only the real external services.
type clientMapObjectServices struct {
	transferBytes    func([]byte)
	readAligned      func([]byte)
	skipBytes        func(int32)
	loadDrawable     func(int32, image.Point) *client.Drawable
	markLoadError    func()
	typeIndexByName  func(string) uint32
	typeIndices      *client.MapDrawableTypeIndices
	linkTeam         func(*client.Drawable)
	findModifier     func(string) unsafe.Pointer
	readOnly         func() bool
	typeByIndex      func(uint16) *client.ObjectType
	typeIndexForCode func(uint16) uint16
	truncatePosition func(float32) int32
	attachToWall     func(*client.Drawable, int32, int32)
	markOnMinimap    func(*client.Drawable)
}

var clientMapObjectServicesFactory = func() clientMapObjectServices {
	return clientMapObjectRuntime(cryptfile.Global(), GetClient())
}

// GAME.EXE PE32 file offset 0x4D040. Object type class is at +0x20.
func isImmobileMapObjectType_44D040(objectType *client.ObjectType) bool {
	return objectType != nil && objectType.ObjClass.Has(object.ClassImmobile)
}

// GAME.EXE PE32 file offset 0x4D060. Object type subclass is at +0x24.
func isImmobileObeliskType_44D060(objectType *client.ObjectType) bool {
	return isImmobileMapObjectType_44D040(objectType) &&
		objectType.ObjSubClass.AsOther().HasAny(object.OtherVisibleObelisk|object.OtherInvisibleObelisk)
}

// GAME.EXE PE32 file offset 0x4D090.
func isClientMapObjectType_44D090(objectType *client.ObjectType) bool {
	return objectType != nil && objectType.ObjClass.HasAny(object.ClassImmobile|object.ClassClientPersist)
}

// ReadClientMapObjectData_4AC610 reads the ObjectData section into the receiving
// client's drawable list. GAME.EXE PE32 file offset 0xAC610.
func ReadClientMapObjectData_4AC610(file *cryptfile.CryptFile, receiving Client) int32 {
	services := clientMapObjectRuntime(file, receiving)
	services.typeIndices = &receiving.Cli().Things.MapDrawableTypes
	return readClientMapObjectData_4AC610(services)
}

// Deprecated: Use ReadClientMapObjectData_4AC610.
func Nox_client_mapSpecialRWObjectData_4AC610() int32 {
	return readClientMapObjectData_4AC610(clientMapObjectServicesFactory())
}

func clientMapObjectRuntime(file *cryptfile.CryptFile, receiving Client) clientMapObjectServices {
	return clientMapObjectServices{
		transferBytes: func(dst []byte) { _, _ = file.ReadWrite(dst) },
		readAligned:   func(item []byte) { _ = file.ReadAlignedItem_426C20(item) },
		skipBytes:     func(size int32) { _ = file.SkipRelative_426AA0(size) },
		loadDrawable: func(typeIndex int32, position image.Point) *client.Drawable {
			return receiving.LoadAndLinkDrawable_45A360(int(typeIndex), position)
		},
		markLoadError:   func() { receiving.Cli().MarkDrawableLoadError_4356E0() },
		typeIndexByName: func(name string) uint32 { return uint32(receiving.Cli().Things.IndByID(name)) },
		linkTeam: func(drawable *client.Drawable) {
			front := receiving.Cli()
			world := front.Server
			world.TeamCreateAtImpl4191D0(drawable.TeamVal.ID, &drawable.TeamVal, 0, drawable.NetCode32, 0, teamCreateAtRuntimeNative4191D0(world, front))
		},
		findModifier: func(name string) unsafe.Pointer {
			modifiers := &receiving.Cli().Server.Modif
			index := modifiers.ModifierEffectIndexByName_413290(name)
			return unsafe.Pointer(modifiers.ModifierEffectByIndex_413330(index))
		},
		readOnly: file.ReadOnly,
		typeByIndex: func(typeIndex uint16) *client.ObjectType {
			return receiving.Cli().Things.TypeByInd(int(typeIndex))
		},
		typeIndexForCode: func(typeCode uint16) uint16 {
			return uint16(MapObjectTypeIndexOnFile_42C2B0(file, typeCode))
		},
		truncatePosition: server.X87TruncateSignedDWORD419A70,
		attachToWall: func(drawable *client.Drawable, wallX, wallY int32) {
			attachMapDrawableToWall_410390(receiving.Cli().Server, drawable.C(), wallX, wallY)
		},
		markOnMinimap: func(drawable *client.Drawable) {
			receiving.Cli().Objs.AddMinimapMarkerReasons_459DD0(drawable, ntype.MinimapMarkerObject)
		},
	}
}

type clientMapObjectStream struct {
	services         clientMapObjectServices
	payloadBytesRead *uint32
}

func (stream clientMapObjectStream) transfer(dst []byte) {
	stream.services.transferBytes(dst)
	*stream.payloadBytesRead += uint32(len(dst))
}
func (stream clientMapObjectStream) byte() byte {
	var value [1]byte
	stream.transfer(value[:])
	return value[0]
}
func (stream clientMapObjectStream) uint16() uint16 {
	var value [2]byte
	stream.transfer(value[:])
	return binary.LittleEndian.Uint16(value[:])
}
func (stream clientMapObjectStream) uint32() uint32 {
	var value [4]byte
	stream.transfer(value[:])
	return binary.LittleEndian.Uint32(value[:])
}
func (stream clientMapObjectStream) skip(bytes int32) {
	stream.services.skipBytes(bytes)
	*stream.payloadBytesRead += uint32(bytes)
}
func (stream clientMapObjectStream) countedName() string {
	name := make([]byte, stream.byte())
	stream.transfer(name)
	for index, char := range name {
		if char == 0 {
			return string(name[:index])
		}
	}
	return string(name)
}

// The preserved-bit masks are from GAME.EXE 004ABF89 and 004ABFA3.
func applyMapDrawableFlags(drawable *client.Drawable, mapFlags uint32) {
	drawable.ObjFlags = object.Flags(mapFlags) | (drawable.ObjFlags & 0xEEBF7E9D)
}
func applyMapDrawableXStatus(drawable *client.Drawable, mapXStatus uint32) {
	drawable.XStatusFlags = mapXStatus | (drawable.XStatusFlags & 0xffffffA1)
}

// readLegacyMapDrawable_4ABDA0 reads the shared drawable fields before base
// version 61. GAME.EXE PE32 file offset 0xABDA0.
func readLegacyMapDrawable_4ABDA0(typeIndex int32, baseVersion, objectVersion int16, stream clientMapObjectStream) *client.Drawable {
	objectExtent, objectFlags := stream.uint32(), stream.uint32()
	var position image.Point
	if objectVersion < 40 || baseVersion < 4 {
		var coordinates [8]byte
		stream.transfer(coordinates[:])
		x := int32(binary.LittleEndian.Uint32(coordinates[:4]))
		y := int32(binary.LittleEndian.Uint32(coordinates[4:]))
		position = image.Pt(int(x), int(y))
	} else {
		x := math.Float32frombits(stream.uint32())
		y := math.Float32frombits(stream.uint32())
		position = image.Pt(int(stream.services.truncatePosition(x)), int(stream.services.truncatePosition(y)))
	}
	if objectVersion >= 10 {
		_ = stream.countedName() // Server object ID.
	}
	// Use explicit zero defaults for the versions that omit these fields.
	var teamID server.TeamID
	var xStatusFlags uint32
	if objectVersion >= 20 {
		teamID = server.TeamID(stream.byte())
	}
	if objectVersion >= 30 {
		_ = stream.byte() // Inventory count.
	}
	if objectVersion >= 40 {
		stream.skip(4) // Object script ID.
		if baseVersion >= 2 {
			var ownedCount uint16
			if baseVersion < 5 {
				ownedCount = uint16(stream.uint32())
			} else {
				ownedCount = stream.uint16()
			}
			stream.skip(int32(uint16(4 * ownedCount)))
		}
		if baseVersion >= 3 {
			xStatusFlags = stream.uint32()
		}
	}
	drawable := stream.services.loadDrawable(typeIndex, position)
	if drawable == nil {
		return nil
	}
	applyMapDrawableFlags(drawable, objectFlags)
	applyMapDrawableXStatus(drawable, xStatusFlags)
	drawable.NetCode32 = objectExtent
	drawable.TeamVal.ID = teamID
	if !noxflags.HasGame(noxflags.GameHost) && teamID != 0 && (!drawable.ObjClass.Has(object.ClassFlag) || !noxflags.HasGame(noxflags.GameModeChat)) {
		stream.services.linkTeam(drawable)
	}
	return drawable
}

// GAME.EXE caches these types in zero-initialized globals without PE32 file
// data. The constants are offsets from the legacy memory map base 005D4594.
const (
	mapFlagMarkerTypeIndex_7141F0        = 1309788
	mapColorLightTypeIndex_7141F4        = 1309792
	mapColorLightMovableTypeIndex_7141F8 = 1309796
	mapTeamBaseTypeIndex_7141FC          = 1309800
	mapPressurePlateTypeIndex_714200     = 1309804
)

func (services clientMapObjectServices) mapDrawableTypes_7141F0() *client.MapDrawableTypeIndices {
	if services.typeIndices != nil {
		return services.typeIndices
	}
	return memmap.PtrT[client.MapDrawableTypeIndices](0x5D4594, mapFlagMarkerTypeIndex_7141F0)
}

// readMapDrawable_4AC020 reads the shared drawable fields, with an optional
// extension in base versions 61 and later. GAME.EXE PE32 file offset 0xAC020.
func readMapDrawable_4AC020(typeIndex int32, objectVersion int16, stream clientMapObjectStream) *client.Drawable {
	baseVersion := int16(1)
	if objectVersion >= 40 {
		versionWord := [2]byte{1}
		stream.transfer(versionWord[:])
		baseVersion = int16(binary.LittleEndian.Uint16(versionWord[:]))
	}
	if baseVersion < 61 {
		return readLegacyMapDrawable_4ABDA0(typeIndex, baseVersion, objectVersion, stream)
	}
	objectExtent := stream.uint32()
	_ = stream.uint32() // Object script ID.
	x := math.Float32frombits(stream.uint32())
	y := math.Float32frombits(stream.uint32())
	// Preserve the two conversion calls' original Y-before-X order.
	positionY := stream.services.truncatePosition(y)
	positionX := stream.services.truncatePosition(x)
	drawable := stream.services.loadDrawable(typeIndex, image.Pt(int(positionX), int(positionY)))
	if drawable == nil {
		return nil
	}
	drawable.NetCode32 = objectExtent
	if stream.byte() != 0 {
		applyMapDrawableFlags(drawable, stream.uint32())
		stream.skip(int32(stream.byte())) // Server object ID.
		drawable.TeamVal.ID = server.TeamID(stream.byte())
		_ = stream.byte() // Inventory count.
		ownedCount := stream.uint16()
		stream.skip(int32(4 * uint32(ownedCount))) // Owned objects' script IDs.
		applyMapDrawableXStatus(drawable, stream.uint32())
		if baseVersion >= 63 {
			// 004F4530 uses 004F5580 to transfer the pickup script handler.
			stream.skip(2)
			stream.skip(int32(stream.uint32()))
			stream.skip(4) // Script handler flags.
		}
		if baseVersion >= 64 {
			stream.skip(4) // Decay frame delta.
		}
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		indices := stream.services.mapDrawableTypes_7141F0()
		if indices.FlagMarker == 0 {
			indices.FlagMarker = stream.services.typeIndexByName("FlagMarker")
		}
		if drawable.TeamVal.ID != 0 && drawable.TypeIDVal != indices.FlagMarker {
			stream.services.linkTeam(drawable)
		}
	}
	return drawable
}

type clientMapObjectKind uint8

// Each format has an original entry point and PE32 file offset in GAME.EXE.
const (
	clientMapImmobileObject clientMapObjectKind = iota // 004AC7B0, offset 0xAC7B0.
	clientMapColorLight                                // 004AC980, offset 0xAC980.
	clientMapTeamBase                                  // 004ACE00, offset 0xACE00.
	clientMapPressurePlate                             // 004ACEF0, offset 0xACEF0.
	clientMapObelisk                                   // 004AD040, offset 0xAD040.
)

func readClientMapObjectPayload(typeIndex int32, kind clientMapObjectKind, services clientMapObjectServices) int32 {
	var payloadBytesRead uint32
	stream := clientMapObjectStream{services, &payloadBytesRead}
	objectVersion := int16(stream.uint16())
	drawable := readMapDrawable_4AC020(typeIndex, objectVersion, stream)
	if drawable == nil {
		services.markLoadError()
		return 0
	}
	switch kind {
	case clientMapImmobileObject:
		switch {
		case drawable.ObjClass.Has(object.ClassDoor):
			direction := stream.uint32()
			lockKind := byte(stream.uint32())
			door := drawable.UnionDoor()
			door.LockKind = lockKind
			door.LockOverlayState = 0
			if lockKind != 0 {
				door.LockOverlayState = 1
			}
			wallDirection := direction
			if objectVersion >= 41 {
				var directionBytes [4]byte
				binary.LittleEndian.PutUint32(directionBytes[:], direction)
				stream.transfer(directionBytes[:])
				wallDirection = binary.LittleEndian.Uint32(directionBytes[:])
			}
			drawable.AngleOrIdleState = byte(direction)
			dx, dy := client.DoorDirectionVector_5B6E58(wallDirection)
			wallX := int32(drawable.WorldPosition.X) + dx/2
			wallY := int32(drawable.WorldPosition.Y) + dy/2
			services.attachToWall(drawable, wallX/23, wallY/23)
		case drawable.ObjClass.Has(object.ClassTrigger):
			width, height := int32(stream.uint32()), int32(stream.uint32())
			drawable.Shape.Box.Width = storeFloat32TowardZero(float64(min(width, 60)))
			drawable.Shape.Box.Height = storeFloat32TowardZero(float64(min(height, 60)))
			drawable.Shape.Box.Calc()
		}
	case clientMapColorLight:
		transferDrawableColorLight_4AC980(drawable, typeIndex, objectVersion, stream)
	case clientMapTeamBase:
		drawable.LastNetworkUpdateFrame = 0
		drawable.SetActive()
		// GAME.EXE 004ACEBD through 004ACED4 write the modifier slots and
		// charge fields at PE32 drawable +0x1B0 through +0x1C2.
		modifiers := (*client.DrawableUnionItem)(unsafe.Pointer(&drawable.Union))
		slots := [4]*unsafe.Pointer{
			&modifiers.EffectivenessModifier, &modifiers.MaterialModifier,
			&modifiers.FirstEnchantment, &modifiers.SecondEnchantment,
		}
		for _, slot := range slots {
			*slot = services.findModifier(stream.countedName())
			modifiers.CurrentCharges = -1
			modifiers.MaxCharges = -1
		}
		return int32(payloadBytesRead)
	case clientMapPressurePlate:
		drawable.LastNetworkUpdateFrame = 0
		drawable.SetActive()
		// GAME.EXE uses the same transfer buffer for width and height.
		var dimension [4]byte
		stream.transfer(dimension[:])
		drawable.Shape.Box.Width = storeFloat32TowardZero(float64(int32(binary.LittleEndian.Uint32(dimension[:]))))
		stream.transfer(dimension[:])
		drawable.Shape.Box.Height = storeFloat32TowardZero(float64(int32(binary.LittleEndian.Uint32(dimension[:]))))
		drawable.Shape.Box.Calc()
		// At PE32 drawable +0x1B0 and +0x1B3, each outline is an RGB triplet.
		outlineRGB := (*[6]byte)(unsafe.Pointer(drawable.UnionPlateColors()))
		*outlineRGB = [6]byte{90, 90, 90, 10, 10, 10}
		if objectVersion >= 41 {
			for channel := range outlineRGB {
				stream.transfer(outlineRGB[channel : channel+1])
			}
		}
		return int32(payloadBytesRead)
	case clientMapObelisk:
		if objectVersion >= 61 {
			_ = stream.uint32() // Mana is used by the server's 004F6F60 transfer.
			if stream.byte() == 1 {
				services.markOnMinimap(drawable)
			}
		}
	}
	drawable.LastNetworkUpdateFrame = 0
	drawable.SetActive()
	return int32(payloadBytesRead)
}

// transferDrawableColorLight_4AC980 implements the light fields following the
// common sprite record. GAME.EXE 004ACD58 rebuilds the counts at PE32 +0x1B0.
func transferDrawableColorLight_4AC980(drawable *client.Drawable, typeIndex int32, version int16, stream clientMapObjectStream) {
	light := drawable.LightXferData()
	for _, field := range drawableLightBaseMapFields {
		stream.transfer(light[field.offset : field.offset+field.size])
	}
	if version < 2 {
		resetLegacyDrawableLightAnimation(&light)
	} else {
		for _, field := range drawableLightAnimationMapFields {
			stream.transfer(light[field.offset : field.offset+field.size])
		}
		switch {
		case version >= 42:
			stream.transfer(light[lightMapSubtractLightOffset:lightMapAnimationFlagsOffset])
		case version == 41:
			// The original reuses the low byte of the type index for this transfer.
			subtractLight := [1]byte{byte(typeIndex)}
			stream.transfer(subtractLight[:])
			binary.LittleEndian.PutUint32(light[lightMapSubtractLightOffset:], uint32(subtractLight[0]))
		}
	}
	rebuildAnimationState := stream.services.readOnly()
	if version < 2 && rebuildAnimationState && invLightLegacyTooBright4F5AA0(&light) {
		clampLegacyMapLight_484CE0(&light)
		rebuildAnimationState = stream.services.readOnly()
	}
	if rebuildAnimationState {
		counts := drawable.ColorLightKeyframeCountsWord()
		keyframeCounts := *counts & 0xff000000
		for i := range lightMapKeyframeSlots {
			colorOffset := lightMapColorKeyframesOffset + 3*i
			if light[colorOffset]|light[colorOffset+1]|light[colorOffset+2] != 0 {
				keyframeCounts++
			}
			if light[lightMapIntensityKeyframesOffset+i] != 0 {
				keyframeCounts += 1 << 8
			}
			if light[lightMapPenumbraKeyframesOffset+i] != 0 {
				keyframeCounts += 1 << 16
			}
		}
		*counts = keyframeCounts
		directionUnits := uint32(binary.LittleEndian.Uint16(light[lightMapDirectionOffset:]))
		rotationStartDegrees := uint16(directionUnits * 360 >> 16)
		binary.LittleEndian.PutUint16(light[lightMapRotationStartOffset:], rotationStartDegrees)
	}
	drawable.ApplyLightXferData(&light)
}

func readClientMapImmobileObject_4AC7B0(typeIndex int32, services clientMapObjectServices) int32 {
	return readClientMapObjectPayload(typeIndex, clientMapImmobileObject, services)
}

func readClientMapPressurePlate_4ACEF0(typeIndex int32, services clientMapObjectServices) int32 {
	return readClientMapObjectPayload(typeIndex, clientMapPressurePlate, services)
}

func readClientMapObeliskPayload_4AD040(typeIndex int32, services clientMapObjectServices) int32 {
	return readClientMapObjectPayload(typeIndex, clientMapObelisk, services)
}

// readClientMapObject_4AC6E0 matches the named special types before testing
// obelisk and generic immobile classes. GAME.EXE PE32 file offset 0xAC6E0.
func readClientMapObject_4AC6E0(typeIndex uint16, services clientMapObjectServices) int32 {
	indices := services.mapDrawableTypes_7141F0()
	if indices.ColorLight == 0 {
		indices.ColorLight = services.typeIndexByName("ColorLight")
		indices.ColorLightMovable = services.typeIndexByName("ColorLightMovable")
		indices.TeamBase = services.typeIndexByName("TeamBase")
		indices.PressurePlate = services.typeIndexByName("PressurePlate")
	}
	switch index := uint32(typeIndex); {
	case index == indices.ColorLight, index == indices.ColorLightMovable:
		return readClientMapObjectPayload(int32(typeIndex), clientMapColorLight, services)
	case index == indices.TeamBase:
		return readClientMapObjectPayload(int32(typeIndex), clientMapTeamBase, services)
	case index == indices.PressurePlate:
		return readClientMapPressurePlate_4ACEF0(int32(typeIndex), services)
	case isImmobileObeliskType_44D060(services.typeByIndex(typeIndex)):
		return readClientMapObeliskPayload_4AD040(int32(typeIndex), services)
	case isImmobileMapObjectType_44D040(services.typeByIndex(typeIndex)):
		return readClientMapImmobileObject_4AC7B0(int32(typeIndex), services)
	default:
		return 0
	}
}

func readClientMapObjectData_4AC610(services clientMapObjectServices) int32 {
	word := [2]byte{1}
	services.transferBytes(word[:])
	sectionVersion := int16(binary.LittleEndian.Uint16(word[:]))
	if sectionVersion > 1 || !services.readOnly() {
		return 0
	}
	for {
		word = [2]byte{}
		services.transferBytes(word[:])
		typeCode := binary.LittleEndian.Uint16(word[:])
		if typeCode == 0 {
			return 1
		}
		var alignedSize [4]byte
		services.readAligned(alignedSize[:])
		payloadRemaining := int32(binary.LittleEndian.Uint32(alignedSize[:]))
		typeIndex := services.typeIndexForCode(typeCode)
		if typeIndex == 0 {
			return 0
		}
		if isClientMapObjectType_44D090(services.typeByIndex(typeIndex)) {
			payloadRemaining -= readClientMapObject_4AC6E0(typeIndex, services)
		}
		if payloadRemaining > 0 {
			services.skipBytes(payloadRemaining)
		}
	}
}
