package legacy

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const mapGroupNameCapacity505C30 = 76

type mapGroupReadHooks505C30 struct {
	currentMap string
	skip       bool
	addGroup   func(name string, index uint32, kind server.MapGroupKind)
	addItem    func(index uint32, kind server.MapGroupKind, item mapGroupItemRecord505C30)
}

// readMapGroups_505D9F reads versioned GroupData and forwards records in file
// order. GAME.EXE PE32 file offsets 0x105C30 for the version word and 0x105D9F
// for the read branch.
func readMapGroups_505D9F(cf *cryptfile.CryptFile, hooks mapGroupReadHooks505C30) error {
	if cf == nil {
		return fmt.Errorf("map group read: nil crypt file")
	}
	if !cf.ReadOnly() {
		return fmt.Errorf("map group read: crypt file is not read-only")
	}

	rawVersion, err := cf.ReadU16()
	if err != nil {
		return fmt.Errorf("map group version: %w", err)
	}
	version := int16(rawVersion)
	if version > 3 {
		return fmt.Errorf("unsupported map group version: %d", version)
	}
	rawCount, err := cf.ReadU32()
	if err != nil {
		return fmt.Errorf("map group count: %w", err)
	}
	count := int32(rawCount)
	if count <= 0 {
		return nil
	}

	for recordIndex := int32(0); recordIndex < count; recordIndex++ {
		name, err := readMapGroupName_505DC2(cf)
		if err != nil {
			return fmt.Errorf("map group %d name: %w", recordIndex, err)
		}
		name, err = qualifyMapGroupName_505DE5(version, hooks.currentMap, name)
		if err != nil {
			return fmt.Errorf("map group %d name: %w", recordIndex, err)
		}
		rawKind, err := cf.ReadU8()
		if err != nil {
			return fmt.Errorf("map group %d type: %w", recordIndex, err)
		}
		kind := server.MapGroupKind(rawKind)
		groupIndex, err := cf.ReadU32()
		if err != nil {
			return fmt.Errorf("map group %d index: %w", recordIndex, err)
		}
		if !hooks.skip && hooks.addGroup != nil {
			hooks.addGroup(name, groupIndex, kind)
		}

		rawItemCount, err := cf.ReadU32()
		if err != nil {
			return fmt.Errorf("map group %d item count: %w", recordIndex, err)
		}
		itemCount := int32(rawItemCount)
		for itemIndex := int32(0); itemIndex < itemCount; itemIndex++ {
			item, err := readMapGroupMember_506012(cf, kind)
			if err != nil {
				return fmt.Errorf("map group %d item %d: %w", recordIndex, itemIndex, err)
			}
			if !hooks.skip && hooks.addItem != nil {
				hooks.addItem(groupIndex, kind, item)
			}
		}
	}
	return nil
}

func readMapGroupName_505DC2(cf *cryptfile.CryptFile) (string, error) {
	nameLength, err := cf.ReadU8()
	if err != nil {
		return "", err
	}
	if nameLength > mapGroupNameCapacity505C30 {
		return "", fmt.Errorf("name record is too long: %d bytes", nameLength)
	}
	nameBytes := make([]byte, int(nameLength))
	if _, err := io.ReadFull(cf, nameBytes); err != nil {
		return "", err
	}
	if terminator := bytes.IndexByte(nameBytes, 0); terminator >= 0 {
		nameBytes = nameBytes[:terminator]
	} else if nameLength == mapGroupNameCapacity505C30 {
		return "", fmt.Errorf("name record fills native buffer without a terminator")
	}
	return string(nameBytes), nil
}

// qualifyMapGroupName_505DE5 applies the legacy map prefixes used before
// GroupData version three. GAME.EXE PE32 file offset 0x105DE5.
func qualifyMapGroupName_505DE5(version int16, currentMap, name string) (string, error) {
	switch {
	case version < 2:
		if len(currentMap)+1+len(name) >= 0x35 {
			return "", fmt.Errorf("qualified name is too long")
		}
		return currentMap + ".map:" + name, nil
	case version == 2:
		name = secondGroupNameToken_505EF0(name)
		if name == "" {
			return "", fmt.Errorf("version 2 name has no second component")
		}
		if len(currentMap)+1+len(name) >= 0x35 {
			return "", fmt.Errorf("qualified name is too long")
		}
		return currentMap + ":" + name, nil
	default:
		return name, nil
	}
}

func secondGroupNameToken_505EF0(remainingName string) string {
	var tokenIndex int
	for len(remainingName) != 0 {
		remainingName = strings.TrimLeft(remainingName, ":")
		if len(remainingName) == 0 {
			return ""
		}
		tokenEnd := strings.IndexByte(remainingName, ':')
		if tokenEnd < 0 {
			tokenEnd = len(remainingName)
		}
		tokenIndex++
		if tokenIndex == 2 {
			return remainingName[:tokenEnd]
		}
		remainingName = remainingName[tokenEnd:]
	}
	return ""
}

func readMapGroupMember_506012(cf *cryptfile.CryptFile, kind server.MapGroupKind) (mapGroupItemRecord505C30, error) {
	var item mapGroupItemRecord505C30
	switch kind {
	case server.MapGroupObjects, server.MapGroupWaypoints, server.MapGroupGroups:
		index, err := cf.ReadU32()
		if err != nil {
			return item, err
		}
		item.indexOrWallX = index
	case server.MapGroupWalls:
		wallX, err := cf.ReadU32()
		if err != nil {
			return item, err
		}
		wallY, err := cf.ReadU32()
		if err != nil {
			return item, err
		}
		item.indexOrWallX = wallX
		item.wallY = wallY
	default:
		return item, fmt.Errorf("invalid map group type: %d", kind)
	}
	return item, nil
}
