package legacy

import (
	"runtime"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Defaults use the actual existing product services. Observation occurs before
// this function, before GetServer or any typed helper conversion/admission.
func settingEligibilityNativeServiceDefault40AA70(site uint32, arguments []settingEligibilityNativeArg40AA70) settingEligibilityNativeReply40AA70 {
	defer func() { runtime.KeepAlive(arguments) }()
	switch site {
	case 0x40AA72:
		return settingEligibilityNativeReply40AA70{Pointer: serverSettingsAddress_416640()}
	case 0x40AA8A, 0x40AACF, 0x40AB02, 0x40AB10, 0x40AB49, 0x40AB77, 0x40AB88:
		return settingEligibilityNativeReply40AA70{Word: rawDefaultDamageGameFlagsNative4E0B30(arguments[0].Word)}
	case 0x40AA96:
		return settingEligibilityNativeReply40AA70{Word: uint32(countRoundParticipantsNative_40A770())}
	case 0x40AAC1:
		return settingEligibilityNativeReply40AA70{Word: uint32(privateChatTeamsEnabled_40A740())}
	case 0x40AAED:
		return settingEligibilityNativeReply40AA70{Pointer: unsafe.Pointer(GetServer().S().Teams.ByPrivateTeamID_418AE0(int(int32(arguments[0].Word))))}
	case 0x40AB1E:
		return settingEligibilityNativeReply40AA70{Word: rawDefaultDamageGameplayFlagsNative4E0B30(int32(arguments[0].Word))}
	case 0x40AB34, 0x40AB56:
		return settingEligibilityNativeReply40AA70{Word: uint32(registeredTeamCount_417DE0())}
	case 0x40AB63:
		return settingEligibilityNativeReply40AA70{Word: uint32(mapFlagObjectCount_417DC0())}
	case 0x40AB94:
		return settingEligibilityNativeReply40AA70{Pointer: unsafe.Pointer(GetServer().S().Players.First())}
	case 0x40ABA8:
		return settingEligibilityNativeReply40AA70{Pointer: unsafe.Pointer(GetServer().S().Players.Next((*server.Player)(arguments[0].Pointer)))}
	case 0x40ABBC:
		return settingEligibilityNativeReply40AA70{Word: uint32(eliminationGraceElapsedNative_40AA00())}
	default:
		panic("unknown setting eligibility service site")
	}
}

func matchEntryServiceInWorld40AA70(world *server.Server, site uint32, arguments []settingEligibilityNativeArg40AA70) settingEligibilityNativeReply40AA70 {
	switch site {
	case 0x40AA72:
		return settingEligibilityNativeReply40AA70{Pointer: unsafe.Pointer(world.PublishedSettings_62F0D0())}
	case 0x40AA8A, 0x40AACF, 0x40AB02, 0x40AB10, 0x40AB49, 0x40AB77, 0x40AB88:
		enabled := GameFlagsInWorld_40A5B0(world).Has(noxflags.GameFlag(arguments[0].Word))
		return settingEligibilityNativeReply40AA70{Word: uint32(bool2int(enabled))}
	case 0x40AA96:
		return settingEligibilityNativeReply40AA70{Word: uint32(CountRoundParticipantsInWorld_40A770(world))}
	case 0x40AAC1:
		return settingEligibilityNativeReply40AA70{Word: uint32(bool2int(PrivateChatTeamsEnabledInWorld_40A740(world)))}
	case 0x40AAED:
		return settingEligibilityNativeReply40AA70{Pointer: unsafe.Pointer(world.Teams.ByPrivateTeamID_418AE0(int(int32(arguments[0].Word))))}
	case 0x40AB1E:
		enabled := GameplayFlagsInWorld_417D90(world).Has(noxflags.GameplayFlag(arguments[0].Word))
		return settingEligibilityNativeReply40AA70{Word: uint32(bool2int(enabled))}
	case 0x40AB34, 0x40AB56:
		return settingEligibilityNativeReply40AA70{Word: uint32(registeredTeamCountInWorld_417DE0(world))}
	case 0x40AB63:
		return settingEligibilityNativeReply40AA70{Word: uint32(mapFlagObjectCountInWorld_417DC0(world))}
	case 0x40AB94:
		return settingEligibilityNativeReply40AA70{Pointer: unsafe.Pointer(world.Players.First())}
	case 0x40ABA8:
		return settingEligibilityNativeReply40AA70{Pointer: unsafe.Pointer(world.Players.Next((*server.Player)(arguments[0].Pointer)))}
	case 0x40ABBC:
		return settingEligibilityNativeReply40AA70{Word: uint32(EliminationGraceElapsedInWorld_40AA00(world))}
	default:
		panic("unknown setting eligibility service site")
	}
}
