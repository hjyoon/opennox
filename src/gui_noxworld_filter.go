package opennox

import (
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/legacy"
)

// showGameList_4383A0 closes and saves the filter before making the list visible.
func (st *noxWorldNativeState) showGameList_4383A0() {
	if st.filter != nil && !st.filter.GetFlags().IsHidden() {
		st.filter.Hide()
		legacy.HideWOLFilter_489870()
	}
	st.list.Show()
	st.hideWorldMapViews()
	st.showGameListControls(true)
	st.setStatus(noxWorldLocalizedString("ListJoinServer"))
	legacy.SetLobbyListViewState_438450(st.online)
}

// showGameFilters_43A2FB switches views while leaving any room selection to the pointer handler.
func (st *noxWorldNativeState) showGameFilters_43A2FB() {
	if st.filter == nil {
		return
	}
	legacy.SetLobbyHostSelectionActive_69B55C(0)
	st.list.Hide()
	st.hideWorldMapViews()
	st.filter.Show()
	st.showGameListControls(false)
	st.setStatus(noxWorldLocalizedString("FilterMsg"))
}

func (st *noxWorldNativeState) hideWorldMapViews() {
	st.root.ChildByID(10020).Hide()
	st.root.ChildByID(10021).Hide()
}

func (st *noxWorldNativeState) showGameListControls(show bool) {
	for id := uint(10006); id <= 10007; id++ {
		st.root.ChildByID(id).SetEnabled(show)
	}
	for id := uint(10047); id <= 10051; id++ {
		st.root.ChildByID(id).SetHidden(!show)
	}
}

func noxWorldServerPassesFilter(srv discover.Server, internet bool) bool {
	record := noxWorldServerRecord(srv)
	return legacy.WOLServerPassesFilter(internet, &record, srv.FilterInfo != nil)
}
