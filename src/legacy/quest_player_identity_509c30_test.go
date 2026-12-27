package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/server"
)

func TestQuestPlayerIdentityWrappers509C30CopyNativePlayerFields(t *testing.T) {
	previous := questPlayerIdentities509C30
	questPlayerIdentities509C30 = new(server.QuestPlayerIdentityStore)
	t.Cleanup(func() { questPlayerIdentities509C30 = previous })

	pl := new(server.Player)
	pl.SetWOLLoginName("GuideOwner")
	pl.PrivateTeamID = math.MaxUint32
	pl.Info().SetPlayerClass(player.Wizard)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(pl)) <= math.MaxUint32 {
		t.Fatalf("test Player address %#x does not exercise a native high pointer", uintptr(unsafe.Pointer(pl)))
	}

	RememberQuestPlayerIdentity_509C30(pl)
	pl.SetWOLLoginName("mutated")
	pl.PrivateTeamID = 1
	pl.Info().SetPlayerClass(player.Warrior)

	if got := AllowsQuestPlayerIdentity_509CF0("GuideOwner", player.Wizard, math.MaxUint32); got != 1 {
		t.Fatalf("same identity result = %d, want 1", got)
	}
	if got := AllowsQuestPlayerIdentity_509CF0("GuideOwner", player.Warrior, math.MaxUint32); got != 0 {
		t.Fatalf("conflicting identity result = %d, want 0", got)
	}
	probe := new(server.Player)
	probe.SetWOLLoginName("GuideOwner")
	if got := HasQuestPlayerLogin_509D80(probe); got != 1 {
		t.Fatalf("remembered name result = %d, want 1", got)
	}
	ClearQuestPlayerIdentities_509CB0()
	if got := HasQuestPlayerLogin_509D80(probe); got != 0 {
		t.Fatalf("cleared name result = %d, want 0", got)
	}
}

func TestQuestPlayerIdentitiesStayInTheirMatch_509C30(t *testing.T) {
	active, match := server.New(nil, nil, nil), server.New(nil, nil, nil)
	t.Cleanup(active.Close)
	t.Cleanup(match.Close)
	previousStore, previousServer := questPlayerIdentities509C30, GetServer
	questPlayerIdentities509C30 = new(server.QuestPlayerIdentityStore)
	GetServer = func() Server { return disconnectMatchTestHost{world: active} }
	t.Cleanup(func() { questPlayerIdentities509C30, GetServer = previousStore, previousServer })
	outside := active.Players.ResetInd(3)
	local := match.Players.ResetInd(3)
	for _, p := range []*server.Player{outside, local} {
		p.SetWOLLoginName("SharedName")
	}
	outside.Info().SetPlayerClass(player.Warrior)
	outside.PrivateTeamID = 7
	local.Info().SetPlayerClass(player.Conjurer)
	local.PrivateTeamID = math.MaxUint32
	RememberQuestPlayerIdentityInWorld_509C30(active, outside)
	if HasQuestPlayerLogin_509D80(outside) != 1 || HasQuestPlayerLoginInWorld_509D80(match, local) != 0 {
		t.Fatal("the active identity did not use its own roster")
	}
	RememberQuestPlayerIdentityInWorld_509C30(match, local)
	if AllowsQuestPlayerIdentity_509CF0("SharedName", player.Warrior, 7) != 1 ||
		AllowsQuestPlayerIdentityInWorld_509CF0(match, "SharedName", player.Conjurer, math.MaxUint32) != 1 ||
		AllowsQuestPlayerIdentityInWorld_509CF0(match, "SharedName", player.Warrior, 7) != 0 {
		t.Error("matching and conflicting identities did not use the selected match")
	}
	ClearQuestPlayerIdentities_509CB0()
	if HasQuestPlayerLogin_509D80(outside) != 0 || HasQuestPlayerLoginInWorld_509D80(match, local) != 1 {
		t.Error("clearing the active roster affected another match")
	}
}
