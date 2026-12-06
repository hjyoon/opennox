package opennox

import (
	"encoding/binary"
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// generatedMapMetadata is the MapInfo prefix written by GAME.EXE 004D5DB0.
type generatedMapMetadata struct {
	summary              [64]byte  // PE32 +0x000.
	description          [512]byte // PE32 +0x040.
	version              [16]byte  // PE32 +0x240.
	author               [64]byte  // PE32 +0x250.
	authorEmail          [64]byte  // PE32 +0x290.
	secondaryAuthor      [128]byte // PE32 +0x2D0.
	secondaryAuthorEmail [128]byte // PE32 +0x350.
	additionalText       [256]byte // PE32 +0x3D0.
	copyright            [128]byte // PE32 +0x4D0.
	date                 [32]byte  // PE32 +0x550.
	modeFlags            [4]byte   // PE32 +0x570.
}

const (
	generatedMapVersionOffset_5B76EC = 0x5B76EC - 0x587000
	generatedMapAuthorOffset_5B76F0  = 0x5B76F0 - 0x587000
	generatedMapDateLayout           = "Monday, January 2 2006"
)

// populateGeneratedMapMetadata_4D5DB0 is the legacy callback for both mapgen entries.
// GAME.EXE PE32 file offset 0xD5DB0.
func populateGeneratedMapMetadata_4D5DB0(record unsafe.Pointer) {
	writeGeneratedMapMetadata((*generatedMapMetadata)(record), func() string {
		return formatGeneratedMapDate_4D5EC0(time.Now())
	})
}

func writeGeneratedMapMetadata(metadata *generatedMapMetadata, localDate func() string) {
	const generatedTitle = "Generated Map"
	const publisherURL = "http://www.westwood.com"
	alloc.StrCopy(metadata.summary[:], generatedTitle)
	alloc.StrCopy(metadata.description[:], generatedTitle)
	copy(metadata.version[:2], memmap.Slice(0x587000, generatedMapVersionOffset_5B76EC))
	copy(metadata.author[:4], memmap.Slice(0x587000, generatedMapAuthorOffset_5B76F0))
	alloc.StrCopy(metadata.authorEmail[:], publisherURL)
	alloc.StrCopy(metadata.secondaryAuthor[:], publisherURL)
	alloc.StrCopy(metadata.secondaryAuthorEmail[:], publisherURL)
	alloc.StrCopy(metadata.additionalText[:], generatedTitle)
	alloc.StrCopy(metadata.copyright[:], "Westwood Studios")
	alloc.StrCopy(metadata.date[:], localDate())
	binary.LittleEndian.PutUint32(metadata.modeFlags[:], uint32(mapModeCampaign|mapModeQuest))
}
