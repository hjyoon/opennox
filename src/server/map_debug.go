package server

import (
	"fmt"
	"slices"
	"strings"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

type mapDebugRecord struct {
	key   string // PE32 +0x00, the 80-byte C string at GAME.EXE 0057C52D.
	value string // PE32 +0x50, the 256-byte C string at GAME.EXE 0057C54E.
}

type serverMapDebug struct {
	records []mapDebugRecord // GAME.EXE 0083C89C is the head of the new-to-old list.
}

func (d *serverMapDebug) Reset() {
	d.records = nil
}

// Add places a record at the head in GAME.EXE 0057C500 (PE32 offset 0x17C500).
func (d *serverMapDebug) Add(key, value string) {
	key, _, _ = strings.Cut(key, "\x00")
	value, _, _ = strings.Cut(value, "\x00")
	d.records = append(d.records, mapDebugRecord{key: key, value: value})
}

// remove_57C5A0 removes only the newest exact C-string match. The editor
// operation is separate from Reset, which discards every record on map load.
func (d *serverMapDebug) remove_57C5A0(key string) {
	key, _, _ = strings.Cut(key, "\x00")
	for i, record := range slices.Backward(d.records) {
		if record.key == key {
			d.records = slices.Delete(d.records, i, i+1)
			return
		}
	}
}

// Get returns records in lookup order. GAME.EXE 0057C490 (PE32 offset
// 0x17C490) takes the first exact key match in that order.
func (d *serverMapDebug) Get(key string) []string {
	var values []string
	for _, record := range slices.Backward(d.records) {
		if record.key == key {
			values = append(values, record.value)
		}
	}
	return values
}

// readMapDebugRecords_5061C0 decodes DebugData and adds records on the host.
// GAME.EXE PE32 file offset 0x1061C0.
func (d *serverMapDebug) readMapDebugRecords_5061C0(mapFile *cryptfile.CryptFile) error {
	version, err := mapFile.ReadU16()
	if err != nil {
		return fmt.Errorf("cannot read DebugData version: %w", err)
	}
	if int16(version) < 1 {
		return fmt.Errorf("unsupported DebugData version: %d", int16(version))
	}
	recordCount, err := mapFile.ReadU32()
	if err != nil {
		return fmt.Errorf("cannot read DebugData record count: %w", err)
	}
	for recordIndex := int32(0); recordIndex < int32(recordCount); recordIndex++ {
		key, err := mapFile.ReadString32()
		if err != nil {
			return err
		}
		value, err := mapFile.ReadString32()
		if err != nil {
			return err
		}
		if !noxflags.HasGame(noxflags.GameMapGeneration) && noxflags.HasGame(noxflags.GameHost) {
			d.Add(key, value)
		}
	}
	return nil
}

// Each with no keys walks the GAME.EXE list through 0057C3E0 and 0057C3F0
// (PE32 offsets 0x17C3E0 and 0x17C3F0).
func (d *serverMapDebug) Each(keys []string, visit func(key, value string)) {
	if len(keys) != 0 {
		for _, key := range keys {
			for _, value := range d.Get(key) {
				visit(key, value)
			}
		}
		return
	}
	for _, record := range slices.Backward(d.records) {
		visit(record.key, record.value)
	}
}

// writeMapDebugRecords_50610D writes the record count and C strings, including
// the NUL in each string length. GAME.EXE PE32 file offset 0x10610D.
func (d *serverMapDebug) writeMapDebugRecords_50610D(mapFile *cryptfile.CryptFile) error {
	if err := mapFile.WriteU16(1); err != nil {
		return err
	}
	if err := mapFile.WriteU32(uint32(len(d.records))); err != nil {
		return err
	}
	for _, record := range slices.Backward(d.records) {
		if err := mapFile.WriteString32(record.key + "\x00"); err != nil {
			return err
		}
		if err := mapFile.WriteString32(record.value + "\x00"); err != nil {
			return err
		}
	}
	return nil
}

// ReadWriteDebugData transfers the map's DebugData section at GAME.EXE
// 005060D0 (PE32 file offset 0x1060D0).
func (d *serverMapDebug) ReadWriteDebugData(mapFile *cryptfile.CryptFile) error {
	if mapFile.ReadOnly() {
		return d.readMapDebugRecords_5061C0(mapFile)
	}
	return d.writeMapDebugRecords_50610D(mapFile)
}
