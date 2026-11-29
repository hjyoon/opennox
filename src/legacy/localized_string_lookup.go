package legacy

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func loadLocalizedString(key, source string) *uint16 {
	text := GetServer().S().Strings().GetStringInFile(strman.ID(key), source)
	return alloc.InternCString16(text)
}
