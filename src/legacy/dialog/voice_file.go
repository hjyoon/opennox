package dialog

import (
	"sync"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type voiceFileKey struct {
	variant  strman.VoiceKey
	filename string
}

var voiceFileRefs = struct {
	sync.Mutex
	refs map[voiceFileKey]*byte
}{refs: make(map[voiceFileKey]*byte)}

// VoiceFileRef_40F2A9 returns one stable filename reference per localized
// voice record. GAME.EXE 0040FAD4 stores a separate allocation for each
// variant, and 0044D4C7 compares those addresses during playback.
func VoiceFileRef_40F2A9(variant strman.Variant) *byte {
	key := voiceFileKey{variant: variant.VoiceKey(), filename: variant.Str2}
	if key.variant == (strman.VoiceKey{}) {
		if key.filename == "" {
			return nil
		}
		return alloc.InternCString(key.filename)
	}
	voiceFileRefs.Lock()
	defer voiceFileRefs.Unlock()
	ref := voiceFileRefs.refs[key]
	if ref == nil {
		ref, _ = alloc.CString(key.filename)
		voiceFileRefs.refs[key] = ref
	}
	return ref
}

func (d *Dialog) QueueLocalizedDialog_44D900(variant strman.Variant, volume int) int {
	if *d.enabled_5A4FE0 == 0 {
		return 1
	}
	return d.QueueDialogFileRef_44D900(VoiceFileRef_40F2A9(variant), volume)
}
