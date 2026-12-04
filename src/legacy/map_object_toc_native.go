package legacy

import (
	"fmt"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func readMapObjectTOC(cf *cryptfile.CryptFile) error {
	count, err := cf.ReadU16()
	if err != nil {
		return err
	}
	if count == 0 {
		return nil
	}
	var findTypeIndex func(string) int
	if noxflags.HasGame(noxflags.GameClient) && !noxflags.HasGame(noxflags.GameHost) {
		findTypeIndex = GetClient().Cli().Things.IndByID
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

func writeMapObjectTOC(cf *cryptfile.CryptFile) error {
	BuildMapObjectTypeTOC_42BFE0()
	if err := cf.WriteU16(MapObjectTypeCodeCount_42C300()); err != nil {
		return err
	}
	types := &GetServer().S().Types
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

func readWriteMapObjectTypeTOC_428B30(cf *cryptfile.CryptFile) error {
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
		return readMapObjectTOC(cf)
	}
	return writeMapObjectTOC(cf)
}
