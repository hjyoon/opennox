package legacy

import (
	"encoding/binary"
	"log/slog"
	"strings"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type objectDeathIdentities struct {
	Player           unsafe.Pointer
	Potion           unsafe.Pointer
	ImpEgg           unsafe.Pointer
	Glyph            unsafe.Pointer
	Barrel           unsafe.Pointer
	CreateObject     unsafe.Pointer
	SpawnObject      unsafe.Pointer
	Polyp            unsafe.Pointer
	Marker           unsafe.Pointer
	Weapon           unsafe.Pointer
	Armor            unsafe.Pointer
	Boulder          unsafe.Pointer
	GameBall         unsafe.Pointer
	MonsterGenerator unsafe.Pointer
}

var playerDieAnkhType54D2B0 uint32

func init() {
	server.RegisterObjectDeathGo("PlayerDie", objectDeathIDs.Player, func(unit *server.Object) {
		playerDieCall54D2B0(unit)
	}, 0)
	server.RegisterObjectDeathGo("PotionDie", objectDeathIDs.Potion, func(obj *server.Object) {
		potionDieCall54CBB0(obj)
	}, 0)
	server.RegisterObjectDeathGo("ImpEggDie", objectDeathIDs.ImpEgg, func(obj *server.Object) {
		impEggDieCall54CAE0(obj)
	}, 0)
	server.RegisterObjectDeathGo("GlyphDie", objectDeathIDs.Glyph, func(obj *server.Object) {
		glyphDieCall54DF30(obj)
	}, 0)
	server.RegisterObjectDeathGo("BarrelDie", objectDeathIDs.Barrel, func(obj *server.Object) {
		barrelDieCall54DFA0(obj)
	}, 0)
	server.RegisterObjectDeathGo("CreateObjectDie", objectDeathIDs.CreateObject, func(source *server.Object) {
		createObjectDieCall54E010(source)
	}, unsafe.Sizeof(server.CreateSpawnObjectDeathData54E010{}))
	server.RegisterObjectDeathGo("SpawnObjectDie", objectDeathIDs.SpawnObject, func(source *server.Object) {
		spawnObjectDieCall54E070(source)
	}, unsafe.Sizeof(server.CreateSpawnObjectDeathData54E010{}))
	server.RegisterObjectDeathGo("PolypDie", objectDeathIDs.Polyp, func(source *server.Object) {
		polypDieCall54CB10(source)
	}, 0)
	server.RegisterObjectDeathGo("MarkerDie", objectDeathIDs.Marker, func(source *server.Object) {
		markerDieCall54E460(source)
	}, 0)
	server.RegisterObjectDeathGo("WeaponDie", objectDeathIDs.Weapon, equipmentWeaponDeath, 0)
	server.RegisterObjectDeathGo("ArmorDie", objectDeathIDs.Armor, equipmentArmorDeath, 0)
	server.RegisterObjectDeathGo("BoulderDie", objectDeathIDs.Boulder, func(source *server.Object) {
		boulderDieCall54E4B0(source)
	}, 0)
	server.RegisterObjectDeathGo("GameBallDie", objectDeathIDs.GameBall, func(obj *server.Object) {
		gameBallResetCall417F50(GetServer(), obj)
	}, 0)
	server.RegisterObjectDeathGo("MonsterGeneratorDie", objectDeathIDs.MonsterGenerator, func(source *server.Object) {
		monsterGeneratorDieCall54E630(source)
	}, 0)

	server.RegisterObjectDeathParse("CreateObjectDie", parseObjectDeathData)
	server.RegisterObjectDeathParse("SpawnObjectDie", parseObjectDeathData)
}

func createSpawnObjectDeathRuntime54E010() server.CreateSpawnObjectDeathRuntime54E010 {
	outer := GetServer()
	s := outer.S()
	return server.CreateSpawnObjectDeathRuntime54E010{
		NewObjectByTypeID: s.NewObjectByTypeID,
		CreateAt: func(obj *server.Object, pos types.Pointf) {
			outer.CreateObjectAt(obj, nil, pos)
		},
		Audio: func(id uint32, obj *server.Object) {
			s.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
		DelayedDelete: outer.DelayedDelete,
	}
}

func simpleObjectDeathRuntime54CAE0() server.SimpleObjectDeathRuntime54CAE0 {
	outer := GetServer()
	s := outer.S()
	return server.SimpleObjectDeathRuntime54CAE0{
		Audio: func(id uint32, obj *server.Object) {
			s.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
		DelayedDelete: outer.DelayedDelete,
	}
}

func polypDeathRuntime54CB10() server.PolypDeathRuntime54CB10 {
	outer := GetServer()
	s := outer.S()
	return server.PolypDeathRuntime54CB10{
		NewObjectByTypeID: s.NewObjectByTypeID,
		CreateObjectAt: func(obj, owner *server.Object, position types.Pointf) {
			outer.CreateObjectAt(obj, owner, position)
		},
		BalanceFloat: s.Balance.Float,
		TickRate:     s.TickRate,
		Audio: func(id sound.ID, obj *server.Object) {
			s.Audio.EventObj(id, obj, 0, 0)
		},
		DelayedDelete: outer.DelayedDelete,
	}
}

func markerDeathRuntime54E460() server.MarkerDeathRuntime54E460 {
	outer := GetServer()
	s := outer.S()
	return server.MarkerDeathRuntime54E460{
		FindOwnerChainPlayer: func(obj *server.Object) *server.Object {
			return obj.FindOwnerChainPlayer()
		},
		PointFX:       s.SendPointFX_522FF0,
		DelayedDelete: outer.DelayedDelete,
	}
}

func boulderDeathRuntime54E4B0() server.BoulderDeathRuntime54E4B0 {
	outer := GetServer()
	s := outer.S()
	return server.BoulderDeathRuntime54E4B0{
		RandomInt: s.Rand.Logic.IntClamp,
		RandomFloat: func(minimum, maximum float32) float32 {
			return float32(s.Rand.Logic.FloatClamp(float64(minimum), float64(maximum)))
		},
		Audio: func(id sound.ID, obj *server.Object) {
			s.Audio.EventObj(id, obj, 0, 0)
		},
		PointFX:              s.SendPointFX_522FF0,
		NewObjectByTypeID:    s.NewObjectByTypeID,
		RandomReachablePoint: s.RandomReachablePointAround,
		CreateObjectAt: func(obj, owner *server.Object, position types.Pointf) {
			outer.CreateObjectAt(obj, owner, position)
		},
		Raise: func(obj *server.Object, height float32) {
			obj.Raise(height)
		},
		ApplyForce: outer.ApplyForce,
		DecaySetTime: func(obj *server.Object, delay uint32) {
			s.DecaySetTime511660(obj, delay)
		},
		TickRate: s.TickRate,
		PartIndex: func() uint32 {
			return uint32(legacyAddressableWords.boulderDebrisIndex_834ACC)
		},
		SetPartIndex: func(index uint32) {
			legacyAddressableWords.boulderDebrisIndex_834ACC = uint32(index)
		},
		DelayedDelete: outer.DelayedDelete,
	}
}

func monsterGeneratorDeathRuntime54E630() server.MonsterGeneratorDeathRuntime54E630 {
	outer := GetServer()
	s := outer.S()
	return server.MonsterGeneratorDeathRuntime54E630{
		Frame: s.Frame,
		SetQuestTimer: func(frame uint32) {
			SetQuestExitCountdownStart_4D71E0(int(frame))
		},
		SetQuestMode: func(value int32) {
			SetQuestWarpEnabled_4D7520(int(value))
		},
		ScriptCallback: func(callback *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) {
			outer.NoxScriptC().ScriptCallback(callback, caller, trigger, event)
		},
		Audio: func(id sound.ID, obj *server.Object) {
			s.Audio.EventObj(id, obj, 0, 0)
		},
		SendFX: s.QueuePointFXForVisiblePlayers_523030,
		QuestMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeQuest)
		},
		FindOwnerChainPlayer: func(obj *server.Object) *server.Object {
			return obj.FindOwnerChainPlayer()
		},
		NewObjectByTypeID: s.NewObjectByTypeID,
		CreateObjectAt: func(obj, owner *server.Object, position types.Pointf) {
			outer.CreateObjectAt(obj, owner, position)
		},
		DelayedDelete: outer.DelayedDelete,
	}
}

var potionDieCall54CBB0 = func(obj *server.Object) {
	server.PotionDieNative54CBB0(obj, simpleObjectDeathRuntime54CAE0())
}

var impEggDieCall54CAE0 = func(obj *server.Object) {
	server.ImpEggDieNative54CAE0(obj, simpleObjectDeathRuntime54CAE0())
}

var barrelDieCall54DFA0 = func(source *server.Object) {
	outer := GetServer()
	s := outer.S()
	if effect := s.NewObjectByTypeID("BarrelBreaking"); effect != nil {
		outer.CreateObjectAt(effect, nil, source.Pos())
	}
	s.Audio.EventObj(sound.SoundBarrelBreak, source, 0, 0)
	spawnSomeBarrel4E7470(source, barrelSpawnHooks4E7470[*server.Object, *server.Object, types.Pointf]{
		unitName: func(obj *server.Object) string {
			return s.Types.ByInd(int(obj.TypeInd)).ID()
		},
		randomInt: func(minimum, maximum int32) int32 {
			return int32(s.Rand.Logic.IntClamp(int(minimum), int(maximum)))
		},
		newObject: s.NewObjectByTypeID,
		randomPoint: func(radius float32) types.Pointf {
			return s.RandomReachablePointAround(radius, source.Pos())
		},
		createAt: func(obj, _ *server.Object, position types.Pointf) {
			outer.CreateObjectAt(obj, nil, position)
		},
	})
	outer.DelayedDelete(source)
}

var createObjectDieCall54E010 = func(source *server.Object) {
	server.CreateObjectDieNative54E010(source, createSpawnObjectDeathRuntime54E010())
}

var spawnObjectDieCall54E070 = func(source *server.Object) {
	server.SpawnObjectDieNative54E070(source, createSpawnObjectDeathRuntime54E010())
}

var polypDieCall54CB10 = func(source *server.Object) {
	server.PolypDieNative54CB10(source, polypDeathRuntime54CB10())
}

var markerDieCall54E460 = func(source *server.Object) {
	server.MarkerDieNative54E460(source, markerDeathRuntime54E460())
}

var boulderDieCall54E4B0 = func(source *server.Object) {
	server.BoulderDieNative54E4B0(source, boulderDeathRuntime54E4B0())
}

var monsterGeneratorDieCall54E630 = func(source *server.Object) {
	server.MonsterGeneratorDieNative54E630(source, monsterGeneratorDeathRuntime54E630())
}

var playerDieCall54D2B0 = func(unit *server.Object) {
	s := GetServer().S()
	handled := server.PlayerDieCompetitiveNative54D2B0(unit, server.PlayerDieRuntime54D2B0{
		GameFlag: func(flag uint32) bool {
			return noxflags.HasGame(noxflags.GameFlag(flag))
		},
		Frame:    s.Frame,
		TickRate: s.TickRate,
		PlayerByIndex: func(ind uint32) *server.Player {
			return s.Players.ByInd(ntype.PlayerInd(ind))
		},
		ObjectByNetCode: s.ObjectFromNetCode4ECCB0,
		InformText: func(code int, packet [14]byte) {
			Nox_xxx_netInformTextMsg2_4DA180(code, unsafe.Pointer(&packet[0]))
		},
		ResetAbility: func(obj *server.Object, ability int32) {
			ResetUnitAbility_4FC0B0(obj, ability)
		},
		GameplayHasRivals: func() bool {
			return HasMatchOpponents_40A8A0() != 0
		},
		PrepareAnkhType: func() {
			if playerDieAnkhType54D2B0 == 0 {
				playerDieAnkhType54D2B0 = uint32(s.Types.IndByID("AnkhTradable"))
			}
		},
		CancelPendingSave: func() {
			SetCoopSaveRequest_4DB170(false, nil, 0)
		},
		Audio: func(id int, obj *server.Object) {
			s.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
		SetPlayerState: Nox_xxx_playerSetState_4FA020,
		RemoveActionShadow: func(obj *server.Object) {
			RemoveObjectShadow_4DA9F0(obj)
		},
		DropAllItems: dropAllItemsCall4EDA40,
		NotifyPlayerDied: func(obj *server.Object) {
			var packet [3]byte
			packet[0] = byte(netmsg.MSG_PLAYER_DIED)
			binary.LittleEndian.PutUint16(packet[1:], uint16(obj.NetCode))
			s.QueueSequencedImportantPacket_4E5390(server.ImportantBroadcastRecipient, packet[:], nil, 0)
		},
		ProtectMana: func(token uint32, delta int16) {
			AdjustProtectedMana_56F9E0(int(token), delta)
		},
		SetBuffFlags: func(obj *server.Object, flags uint32) {
			obj.SetBuffFlags(flags, func(player *server.Player, flags uint32) {
				Nox_xxx_playerResetProtectionCRC_56F7D0(player.ProtUnitBuffs, int(flags))
			})
		},
		CancelAbilities: CancelUnitAbilities_4FC180,
		CancelSpells:    Nox_xxx_playerCancelSpells_4FEAE0,
		CancelTrade:     Nox_xxx_shopCancelSession_510DC0,
		Quest: &server.PlayerDieQuestRuntime54D2B0{
			SendStats: func(index uint8, packet [14]byte) {
				s.QueueUnsequencedImportantPacket_4E5420(int(index), packet[:], nil, 1)
			},
			RecordDeath: server.QuestRecordDeath4D6130,
			ResetPlayer: ResetQuestPlayerStats_4D6000,
			Penalty: func(unit *server.Object) {
				questPenalty54CBD0(unit)
			},
			BalanceFloat: func(key string) float32 {
				return float32(s.Balance.Float(key))
			},
		},
		Unsupported: func(reason string, obj *server.Object) {
			if s.Log != nil {
				s.Log.Error("PlayerDie native branch is not ported",
					slog.String("reason", reason),
					slog.Uint64("unit_ptr", uint64(uintptr(obj.CObj()))),
				)
			}
		},
	}, playerDieCompetitiveRuntime54D2B0())
	if handled {
		return
	}
	// The public C entry shares this native implementation; never recurse
	// into it as a PE32 fallback on an unhandled/invalid owner.
}

var glyphDieCall54DF30 = func(obj *server.Object) {
	GlyphDeath_54DF30(obj)
}

func HasMatchOpponents_40A8A0() int {
	return int(hasMatchOpponentsNative40A8A0())
}
func netInformTextBroadcast4DA180(code int32, data *byte) int32 {
	var storage [6]byte
	var packet []byte
	switch code {
	case 3, 4, 8, 18, 19, 21:
		packet = storage[:]
		copy(packet[2:], unsafe.Slice(data, 4))
	case 5, 6, 7, 9, 10, 11:
		packet = unsafe.Slice(data, 10)
	case 14:
		packet = unsafe.Slice(data, 11)
	default:
		return code
	}
	packet[0], packet[1] = byte(netmsg.MSG_INFORM), byte(code)
	s := GetServer().S()
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		update := (*server.PlayerUpdateData)(unit.UpdateData)
		s.NetList.AddToMsgListCli(ntype.PlayerInd(update.Player.PlayerInd), netlist.Kind1, packet)
	}
	return 0
}

func Nox_xxx_netInformTextMsg2_4DA180(informCode int, messageBuffer unsafe.Pointer) {
	netInformTextBroadcast4DA180(int32(informCode), (*byte)(messageBuffer))
}

func scanThingWord(args string) (word, rest string) {
	const whitespace = " \t\n\r\f\v"
	args = strings.TrimLeft(args, whitespace)
	if end := strings.IndexAny(args, whitespace); end >= 0 {
		return args[:end], args[end:]
	}
	return args, ""
}

func parseObjectDeathData(obj *server.ObjectType, args []string) error {
	text, _, _ := strings.Cut(strings.Join(args, " "), "\x00")
	parseObjectDeathText(text, (*server.CreateSpawnObjectDeathData54E010)(obj.DeathData))
	return nil
}

func parseObjectDeathText(text string, data *server.CreateSpawnObjectDeathData54E010) {
	name, rest := scanThingWord(text)
	if name != "" {
		alloc.StrCopyZero(data.TypeID[:], name)
	}
	effect, _ := scanThingWord(rest)
	data.Sound = uint32(sound.ByName(effect))
}
