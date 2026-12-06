package server

import (
	"strings"

	"github.com/opennox/opennox/v1/internal/thingbin"
)

// sameScriptName_4DA3F0 is the shared waypoint and map group comparison.
// GAME.EXE PE32 file offset 0xDA3F0. The first colon separates an optional
// ASCII case-insensitive namespace from a case-sensitive name.
func sameScriptName_4DA3F0(stored, query string) bool {
	stored, _, _ = strings.Cut(stored, "\x00")
	query, _, _ = strings.Cut(query, "\x00")
	storedNamespace, storedName, storedQualified := strings.Cut(stored, ":")
	queryNamespace, queryName, queryQualified := strings.Cut(query, ":")
	if !storedQualified {
		storedName = storedNamespace
	}
	if !queryQualified {
		queryName = queryNamespace
	}
	return storedName == queryName &&
		(!storedQualified || !queryQualified || thingbin.TypeNameKey(storedNamespace) == thingbin.TypeNameKey(queryNamespace))
}
