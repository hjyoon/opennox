package opennox

import (
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/legacy"
)

func (st *noxWorldNativeState) setFilterVisible(show bool) {
	if show && st.filter == nil {
		return
	}
	legacy.SetLobbyHostSelectionActive_69B55C(0)
	st.clearSelection()
	st.list.SetHidden(show)
	for id := uint(10006); id <= 10007; id++ {
		st.root.ChildByID(id).SetEnabled(!show)
	}
	for id := uint(10047); id <= 10051; id++ {
		st.root.ChildByID(id).SetHidden(show)
	}
	if show {
		st.filter.Show()
		st.setStatus(noxWorldLocalizedString("FilterMsg"))
	} else {
		if st.filter != nil && !st.filter.GetFlags().IsHidden() {
			legacy.HideWOLFilter()
		}
		st.setStatus(noxWorldLocalizedString("ListJoinServer"))
	}
}

func noxWorldServerPassesFilter(srv discover.Server, internet bool) bool {
	record := noxWorldServerRecord(srv)
	return legacy.WOLServerPassesFilter(internet, &record, srv.FilterInfo != nil)
}
