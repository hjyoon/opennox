package legacy

import "github.com/opennox/opennox/v1/server"

func Nox_xxx_shopCancelSession_510DC0(session *server.TradeSession) {
	if session == nil {
		return
	}
	if GetServer != nil {
		if srv := GetServer(); srv != nil && srv.ShopCancelSessionNative510DC0(session) {
			return
		}
	}
	cancelPE32TradeSession(session)
}
