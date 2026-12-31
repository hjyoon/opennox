package legacy

import (
	"bufio"
	"fmt"
	"io"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	soundSetRecordSize = uintptr(84)
	soundSetFieldTable = uintptr(64704)
)

type soundSetRecord struct {
	name string
	data unsafe.Pointer
	next *soundSetRecord
}

var (
	soundSetHead   *soundSetRecord
	soundSetByName = make(map[string]*soundSetRecord)
)

func parseSoundSetBin(path string) error {
	f, err := binfile.BinfileOpen(path, binfile.ReadOnly)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := f.SetKey(5); err != nil {
		return err
	}
	r := bufio.NewReader(f)
	for {
		name, ok := readSoundSetToken(r)
		if !ok {
			return nil
		}
		data, _ := alloc.Malloc(soundSetRecordSize)
		addSoundSetRecord(name, data)

		for {
			field, ok := readSoundSetToken(r)
			if !ok || field == "END" {
				break
			}
			soundName, ok := readSoundSetToken(r)
			if !ok {
				break
			}
			if !setSoundSetField(data, field, uint32(sound.ByLegacyName_40AF50(soundName))) {
				return fmt.Errorf("unknown sound-set field %q", field)
			}
		}
	}
}

func addSoundSetRecord(name string, data unsafe.Pointer) {
	rec := &soundSetRecord{name: name, data: data, next: soundSetHead}
	soundSetHead = rec
	soundSetByName[name] = rec
}

// The original has no known caller. Only release the list once all NPCs
// borrowing its packed sound IDs have been discarded.
func releaseSoundSetDefinitions_4242C0() {
	for rec := soundSetHead; rec != nil; rec = rec.next {
		alloc.FreePtr(rec.data)
	}
	soundSetHead = nil
	clear(soundSetByName)
}

func setSoundSetField(data unsafe.Pointer, field string, value uint32) bool {
	off, ok := soundSetFieldOffset(field)
	if !ok {
		return false
	}
	*(*uint32)(unsafe.Add(data, off)) = value
	return true
}

func readSoundSetToken(r *bufio.Reader) (string, bool) {
	var out []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return "", false
		}
		if b == '/' {
			if next, err := r.Peek(1); err == nil && next[0] == '/' {
				_, _ = r.ReadByte()
				for {
					b, err = r.ReadByte()
					if err != nil || b == '\n' {
						break
					}
				}
				out = out[:0]
				if err == io.EOF {
					return "", false
				}
				continue
			}
		}
		if isLegacyTokenSpace(b) {
			if len(out) == 0 {
				continue
			}
			return string(out), true
		}
		out = append(out, b)
	}
}

func soundSetFieldOffset(name string) (uintptr, bool) {
	for off := soundSetFieldTable; ; off += 8 {
		p := *memmap.PtrPtr(0x587000, off)
		if p == nil {
			return 0, false
		}
		if alloc.GoString((*byte)(p)) == name {
			fieldOff := uintptr(*memmap.PtrUint32(0x587000, off+4))
			if fieldOff < 4 || fieldOff+4 > soundSetRecordSize {
				return 0, false
			}
			return fieldOff, true
		}
	}
}

func getDefaultSoundSet(name string) unsafe.Pointer {
	if rec := soundSetByName[name]; rec != nil {
		return rec.data
	}
	return nil
}

// Names stay in Go ownership; the foreign 84-byte record holds packed sound
// IDs and must never be dereferenced as a native char**. The list also retains
// records hidden by a later definition of the same name.
func soundSetName(data unsafe.Pointer) string {
	if data == nil {
		return ""
	}
	for rec := soundSetHead; rec != nil; rec = rec.next {
		if rec.data == data {
			return rec.name
		}
	}
	for name, rec := range soundSetByName {
		if rec != nil && rec.data == data {
			return name
		}
	}
	return ""
}

func Nox_xxx_parseSoundSetBin_424170(path string) int {
	if err := parseSoundSetBin(path); err != nil {
		binfile.Log.Println(err)
		return 0
	}
	return 1
}

func Nox_xxx_getDefaultSoundSet_424350(name string) unsafe.Pointer {
	return getDefaultSoundSet(name)
}
