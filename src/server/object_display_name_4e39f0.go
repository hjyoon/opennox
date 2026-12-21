package server

import "strings"

const objectDisplayNameSource_5B84FC = `C:\NoxPost\src\Server\DBase\objdb.c`

func objectDisplayNameKey_4E3A07(id string) string {
	if i := strings.LastIndexByte(id, ':'); i >= 0 {
		id = id[i+1:]
	}
	return "NPC:" + strings.ReplaceAll(id, "_", "")
}

// LocalizedObjectDisplayName_4E39F0 resolves the name used by NPC dialogue and
// trading packets. The original type fallback at 004E39FD checks the ID pointer.
func (s *Server) LocalizedObjectDisplayName_4E39F0(target *Object) string {
	if target == nil {
		return ""
	}
	var id string
	if target.IDPtr != nil {
		id = target.ID()
	} else if typ := s.Types.ByInd(int(target.TypeInd)); typ != nil {
		id = typ.ID()
	}
	key := objectDisplayNameKey_4E3A07(id)
	name := s.OriginalLocalizedText_40F1D0(key, objectDisplayNameSource_5B84FC)
	name, _, _ = strings.Cut(name, "\x00")
	return name
}

// Deprecated: use LocalizedObjectDisplayName_4E39F0.
func (s *Server) ShopObjectName4E39F0(target *Object) string {
	return s.LocalizedObjectDisplayName_4E39F0(target)
}
