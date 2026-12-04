package opennox

import (
	"github.com/opennox/lobby"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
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

func noxWorldServerPassesFilter(srv discover.Server) bool {
	record := legacy.Nox_gui_server_ent_t{
		PingMilliseconds: 9999,
		ProtocolVersion:  uint32(noxWorldServerProtocolVersion(srv)),
	}
	if srv.Ping > 0 {
		record.PingMilliseconds = int32(min(srv.Ping.Milliseconds(), int64(^uint32(0)>>1)))
	}
	info := srv.FilterInfo
	if info == nil {
		switch srv.Access {
		case lobby.AccessClosed:
			record.AccessFlags = byte(server.ServerClosed)
		case lobby.AccessPassword:
			record.AccessFlags = byte(server.ServerPrivate)
		}
	} else {
		record.AccessFlags = info.Status
		record.ResolutionAndFlags = info.Resolution
		record.SetFlags(noxflags.GameFlag(info.Flags))
		record.SetMapName(info.MapName)
		record.AllowedSpellMask = info.Spells
		record.AllowedWeaponMask = info.Weapons
		record.AllowedArmorMask = info.Armor
	}
	return legacy.WOLServerPassesFilter(&record, info != nil)
}
