package legacy

import (
	"fmt"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func readMapObjectTOC(cf *cryptfile.CryptFile, receiving *client.Client, world *server.Server) error {
	cf.MapObjectTypeCodeCount = 0
	switch {
	case receiving != nil && mapObjectTOCUsesClientTypes_428C75():
		cf.MapObjectTypeCodes = make(ntype.MapObjectTypeCodes, receiving.Things.TypesCnt())
	case receiving != nil:
		cf.MapObjectTypeCodes = make(ntype.MapObjectTypeCodes, receiving.Server.Types.Count())
	case world != nil:
		cf.MapObjectTypeCodes = make(ntype.MapObjectTypeCodes, world.Types.Count())
	default:
		cf.MapObjectTypeCodes = nil
		ResetMapObjectTypeTOC_42BFB0()
	}
	count, err := cf.ReadU16()
	if err != nil {
		return err
	}
	var name [255]byte
	for range count {
		typeCode, err := cf.ReadU16()
		if err != nil {
			return err
		}
		nameLength, err := cf.ReadU8()
		if err != nil {
			return err
		}
		if err := mapSectionTransfer(cf, name[:nameLength]); err != nil {
			return err
		}
		typeIndex := uint16(mapObjectTypeIndexByName_428C64(alloc.GoStringS(name[:nameLength]), receiving, world))
		setMapObjectTypeCodeOnFile_42C310(cf, typeIndex, typeCode)
	}
	return nil
}

func mapObjectTOCUsesClientTypes_428C75() bool {
	return noxflags.HasGame(noxflags.GameClient) && !noxflags.HasGame(noxflags.GameHost)
}

func mapObjectTypeIndexByName_428C64(name string, receiving *client.Client, world *server.Server) int {
	if receiving == nil && world != nil {
		return world.Types.IndByID(name)
	}
	if mapObjectTOCUsesClientTypes_428C75() {
		if receiving == nil {
			receiving = GetClient().Cli()
		}
		return receiving.Things.IndByID(name)
	}
	if receiving != nil {
		return receiving.Server.Types.IndByID(name)
	}
	return GetServer().S().Types.IndByID(name)
}

// MapObjectTypeIndexOnFile_42C2B0 resolves a code in the catalogue for this map.
func MapObjectTypeIndexOnFile_42C2B0(cf *cryptfile.CryptFile, typeCode uint16) int {
	if cf != nil && cf.MapObjectTypeCodes != nil {
		return cf.MapObjectTypeCodes.IndexForCode(typeCode)
	}
	return MapObjectTypeIndexForCode_42C2B0(typeCode)
}

// MapObjectTypeCodeOnFile_42C2E0 returns the code assigned to a type by the map writer.
func MapObjectTypeCodeOnFile_42C2E0(cf *cryptfile.CryptFile, typeIndex int) uint16 {
	if cf != nil && cf.MapObjectTypeCodes != nil {
		return cf.MapObjectTypeCodes[typeIndex]
	}
	return MapObjectTypeCode_42C2E0(typeIndex)
}

func setMapObjectTypeCodeOnFile_42C310(cf *cryptfile.CryptFile, typeIndex uint16, typeCode uint16) {
	if cf != nil && cf.MapObjectTypeCodes != nil {
		cf.MapObjectTypeCodes[typeIndex] = typeCode
		return
	}
	SetMapObjectTypeCode_42C310(int(typeIndex), typeCode)
}

func mapObjectTypeCodeCountOnFile_42C300(cf *cryptfile.CryptFile) uint16 {
	if cf != nil && cf.MapObjectTypeCodes != nil {
		return cf.MapObjectTypeCodeCount
	}
	return MapObjectTypeCodeCount_42C300()
}

func resetMapObjectTypeTOCOnFile_42BFB0(cf *cryptfile.CryptFile) {
	if cf != nil && cf.MapObjectTypeCodes != nil {
		cf.MapObjectTypeCodes = make(ntype.MapObjectTypeCodes, len(cf.MapObjectTypeCodes))
		cf.MapObjectTypeCodeCount = 0
		return
	}
	ResetMapObjectTypeTOC_42BFB0()
}

func writeMapObjectTOC(cf *cryptfile.CryptFile, world *server.Server) error {
	resetMapObjectTypeTOCOnFile_42BFB0(cf)
	BuildMapObjectTypeTOC_42BFE0(cf, world)
	if err := cf.WriteU16(mapObjectTypeCodeCountOnFile_42C300(cf)); err != nil {
		return err
	}
	types := &mapgenServerInWorld(world).Types
	for typeIndex := range types.Count() {
		typeCode := MapObjectTypeCodeOnFile_42C2E0(cf, typeIndex)
		if typeCode == 0 {
			continue
		}
		if err := cf.WriteU16(typeCode); err != nil {
			return err
		}
		name := []byte(types.ByInd(typeIndex).ID())
		nameLength := byte(len(name))
		if err := cf.WriteU8(nameLength); err != nil {
			return err
		}
		if err := mapSectionTransfer(cf, name[:nameLength]); err != nil {
			return err
		}
	}
	return nil
}

// ReadWriteMapObjectTypeTOC_428B30 transfers the saved name-to-code table.
// Incoming client maps can resolve names through their own type registries.
// GAME.EXE PE32 file offset 0x028B30.
func ReadWriteMapObjectTypeTOC_428B30(cf *cryptfile.CryptFile, receiving *client.Client) error {
	return ReadWriteMapObjectTypeTOCInWorld_428B30(cf, receiving, nil)
}

// ReadWriteMapObjectTypeTOCInWorld_428B30 transfers codes using the specified catalogue.
func ReadWriteMapObjectTypeTOCInWorld_428B30(cf *cryptfile.CryptFile, receiving *client.Client, world *server.Server) error {
	if cf == nil {
		cf = cryptfile.Global()
		if cf == nil {
			return fmt.Errorf("object table of contents requires an open crypt file")
		}
	}
	version, err := cf.ReadWriteU16(1)
	if err != nil {
		return err
	}
	if int16(version) > 1 {
		return fmt.Errorf("unsupported object table of contents version %d", version)
	}
	if cf.ReadOnly() {
		return readMapObjectTOC(cf, receiving, world)
	}
	return writeMapObjectTOC(cf, world)
}
