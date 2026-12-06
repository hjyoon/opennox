package legacy

import "github.com/opennox/opennox/v1/server"

// CancelTradeSession_510DC0 dispatches shop and player trade cancellations.
// GAME.EXE PE32 file offset 0x110DC0.
func CancelTradeSession_510DC0(session *server.TradeSession) {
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

// Deprecated: Use CancelTradeSession_510DC0.
func Nox_xxx_shopCancelSession_510DC0(session *server.TradeSession) {
	CancelTradeSession_510DC0(session)
}
