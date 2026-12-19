package legacy

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func loadLocalizedString(key, source string) *uint16 {
	text := GetServer().S().LocalizedString_40F1D0(strman.ID(key), source)
	return alloc.InternCString16(text)
}

func loadLocalizedVariant(id strman.ID, source string) (strman.Variant, bool) {
	return GetServer().S().LocalizedVariant_40F1D0(id, source)
}
