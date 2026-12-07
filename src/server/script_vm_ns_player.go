package server

import "github.com/opennox/noxscript/ns/v4"

func (s NoxScriptNS) ClearMessages(pl ns.Obj) {
	if pl == nil {
		return
	}
	u := nsToObj(pl)
	s.s.ClearPlayerScriptMessages_4D9760(u)
}
