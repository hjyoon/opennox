package legacy

import (
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/server"
)

var questPlayerIdentities509C30 = new(server.QuestPlayerIdentityStore)

func questPlayerIdentityStoreInWorld_509C30(world *server.Server) *server.QuestPlayerIdentityStore {
	if usesSharedMapState(world) {
		return questPlayerIdentities509C30
	}
	return &world.QuestPlayerIdentities
}

func RememberQuestPlayerIdentity_509C30(p *server.Player) {
	RememberQuestPlayerIdentityInWorld_509C30(nil, p)
}

// RememberQuestPlayerIdentityInWorld_509C30 copies the identity into the match roster.
func RememberQuestPlayerIdentityInWorld_509C30(world *server.Server, p *server.Player) {
	questPlayerIdentityStoreInWorld_509C30(world).Remember(p.WOLLoginName(), p.PlayerClass(), p.PrivateTeamID)
}

func ClearQuestPlayerIdentities_509CB0() {
	questPlayerIdentities509C30.Clear()
}

func AllowsQuestPlayerIdentity_509CF0(name string, class player.Class, id uint32) int {
	return AllowsQuestPlayerIdentityInWorld_509CF0(nil, name, class, id)
}

// AllowsQuestPlayerIdentityInWorld_509CF0 checks for a conflicting identity in this match.
func AllowsQuestPlayerIdentityInWorld_509CF0(world *server.Server, name string, class player.Class, id uint32) int {
	return bool2int(questPlayerIdentityStoreInWorld_509C30(world).Allows(name, class, id))
}

func HasQuestPlayerLogin_509D80(p *server.Player) int {
	return HasQuestPlayerLoginInWorld_509D80(nil, p)
}

// HasQuestPlayerLoginInWorld_509D80 reports whether the match remembers this login.
func HasQuestPlayerLoginInWorld_509D80(world *server.Server, p *server.Player) int {
	return bool2int(questPlayerIdentityStoreInWorld_509C30(world).Contains(p.WOLLoginName()))
}
