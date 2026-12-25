package legacy

import (
	"fmt"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func readMapObjectTOC(cf *cryptfile.CryptFile, receiving *client.Client) error {
	count, err := cf.ReadU16()
	if err != nil {
		return err
	}
	if count == 0 {
		return nil
	}
	var findTypeIndex func(string) int
	if noxflags.HasGame(noxflags.GameClient) && !noxflags.HasGame(noxflags.GameHost) {
		if receiving == nil {
			receiving = GetClient().Cli()
		}
		findTypeIndex = receiving.Things.IndByID
	} else if receiving != nil {
		findTypeIndex = receiving.Server.Types.IndByID
	} else {
		findTypeIndex = GetServer().S().Types.IndByID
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
		typeIndex := uint16(findTypeIndex(alloc.GoStringS(name[:nameLength])))
		SetMapObjectTypeCode_42C310(int(typeIndex), typeCode)
	}
	return nil
}

func writeMapObjectTOC(cf *cryptfile.CryptFile, world *server.Server) error {
	BuildMapObjectTypeTOC_42BFE0(world)
	if err := cf.WriteU16(MapObjectTypeCodeCount_42C300()); err != nil {
		return err
	}
	types := &mapgenServerInWorld(world).Types
	for typeIndex := range types.Count() {
		typeCode := MapObjectTypeCode_42C2E0(typeIndex)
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

// ReadWriteMapObjectTypeTOCInWorld_428B30 writes with the specified server catalogue.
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
	ResetMapObjectTypeTOC_42BFB0()
	if cf.ReadOnly() {
		return readMapObjectTOC(cf, receiving)
	}
	return writeMapObjectTOC(cf, world)
}
