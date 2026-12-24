package legacy

import (
	"context"
	"net/netip"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_moveUpdateSpecial_517970                      func(obj *server.Object)
	WriteConfigLegacy                                     func(name string)
	SetRandomMapNameFromDebugValue_57C490                 func(key string)
	GameBallStatusPointer_4E8310                          func() unsafe.Pointer
	TeamFlagStatusPointer_4E8320                          func(teamID uint8) unsafe.Pointer
	Nox_xxx_GetEndgameDialog                              func() string
	GameGetPlayState                                      func() int
	Nox_xxx_serverHost_43B4D0                             func()
	Nox_xxx_netServerCmd_440950                           func(id byte, cmd string)
	ExecConsoleCmd                                        func(ctx context.Context, cmd string) bool
	NoxGameShowOptionsNative                              func() int
	SendServerPlayerSave_41CC00                           func(savePath string)
	SendMOTDToPlayer_4DD140                               func(playerIndex ntype.PlayerInd)
	Nox_client_getChatMap_49FF40                          func() string
	ResetServerMapState_4D12E0                            func(preservationMode int32)
	Nox_xxx_mapSwitchLevel_4D12E0                         func(preservePlayerState bool)
	DecodeNativeClientPacket                              func(op netmsg.Op, data []byte) int
	Nox_client_getIntroScreenDuration_44E3B0              func() int
	Nox_client_getBriefDuration                           func() int
	Nox_game_exit_xxx2                                    func()
	ShowRoundEndRankView_470510                           func()
	CycleRankView_4703F0                                  func()
	Nox_xxx_cliDrawConnectedLoop_43B360                   func() int
	Nox_client_guiXxxDestroy_4A24A0                       func() int
	RequestClientQuit_4460C0                              func()
	GodModeController4EF500                               func(value uint32)
	Nox_exit                                              func(exitCode int)
	Nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode func(width, height, depth *int)
	StartOptionsMenuSlideOut_4AA9C0                       func() int
	Nox_xxx_mapGenMakeInfo_4D5DB0                         func(mapgenInfo unsafe.Pointer)
	Nox_common_checkMapFile                               func(name string) error
	ReadMapSection_426EA0                                 func(region *ntype.MapRegionCorners, sectionName string) (bool, error)
	ReadPrefabMapSectionInWorld_426EA0                    func(world *server.Server, region *ntype.MapRegionCorners, sectionName string) (bool, error)
	MapgenHostForWorld                                    func(*server.Server) Server
	WriteMapSections_426E20                               func(region *ntype.MapRegionCorners) int
	InitCharacterClothingColors_4A5E90                    func()
	ApplyFireRingModifier_4E05B0                          func(effect unsafe.Pointer, weapon, owner, target *server.Object)
	ApplyBlueFireRingModifier_4E05F0                      func(effect unsafe.Pointer, weapon, owner, target *server.Object)
	NetworkLogPrint                                       func(str string)
	ClientSetServerHost                                   func(addr string)
	Nox_client_joinGame_438A90                            func() int
	SendLegacyServerPassword_5550D0                       func(addr netip.AddrPort, data []byte) (int, error)
	Nox_xxx_netStatsMultiplier_4D9C20                     func(unit *server.Object) int
	PlayerLatency_554240                                  func(playerIndex ntype.PlayerInd) int
	ReceiveClientDatagram_48EA70                          func(playerIndex ntype.PlayerInd, packet []byte) int
	ClientConnectionResponsive_43C6E0                     func() int
	FinishClientTimestampResync_43CF40                    func()
	RequestClientTimestampResync_43CF70                   func()
	Nox_netlist_addToMsgListSrv                           func(ind ntype.PlayerInd, buf []byte) bool
	Nox_xxx_checkSummonedCreaturesLimit_500D70            func(owner *server.Object, guideIndex int32) bool
	Nox_xxx_unitDoSummonAt_5016C0                         func(typeIndex int32, position *types.Pointf, owner *server.Object, direction uint8) *server.Object
	ExpireSpellProjectile_4E71F0                          func(projectile *server.Object)
	Nox_bomberDead_54A150                                 func(obj *server.Object) int
	CollideGlyph_4E9A00                                   func(glyph, target *server.Object, collision unsafe.Pointer)
	Nox_xxx_collideDeathBall_4E9E90                       func(ball, target *server.Object, collision *types.Pointf)
	CastCounterspell_52BBB0                               func(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int
	PickupFood_4F3350                                     func(*server.Object, *server.Object, int32, int32) int32
	PickupUseItem_4F34D0                                  func(*server.Object, *server.Object, int32, int32) int32
	PickupTrap_4F3510                                     func(*server.Object, *server.Object, int32, int32) int32
	PickupTreasure_4F3580                                 func(*server.Object, *server.Object, int32, int32) int32
	PickupAudioEventItem_4F3D50                           func(*server.Object, *server.Object, int32, int32) int32
	PickupTradableAnkh_4F3DD0                             func(*server.Object, *server.Object, int32, int32) int32
	PickupOblivion_53A9C0                                 func(*server.Object, *server.Object, int32, int32) int32
	PickupPotion_4F37D0                                   func(*server.Object, *server.Object, int32, int32) int32
	PickupGold_4F3A60                                     func(*server.Object, *server.Object, int32, int32) int32
	PickupAmmo_4F3B00                                     func(*server.Object, *server.Object, int32, int32) int32
	PickupSpellBook_4F3C60                                func(*server.Object, *server.Object, int32, int32) int32
	PickupAbilityBook_4F3CE0                              func(*server.Object, *server.Object, int32, int32) int32
	ItemAllowedClassMask_57B370                           func(itemClass object.Class, itemSubclass object.SubClass, typeIndex int) byte
	UpdatePlayer_4F8100                                   func(unit *server.Object)
	Nox_xxx_updatePixie_53CD20                            func(pixie *server.Object)
	Nox_xxx_updatePlayerObserver_4E62F0                   func(observer *server.Object)
	UpdateProjectileLifetime_53AC10                       func(projectile *server.Object)
	Nox_xxx_updateDeathBall_53D080                        func(ball *server.Object)
	DetonateGlyphOnUpdate_538280                          func(glyph *server.Object)
	Nox_xxx_playerDisconnByPlrID_4DEB00                   func(id ntype.PlayerInd)
	Nox_xxx_playerCallDisconnect_4DEAB0                   func(playerIndex ntype.PlayerInd, reason int8)
	Nox_xxx_playerCameraUnlock_4E6040                     func(cplayer *server.Object)
	Nox_xxx_playerCameraFollow_4E6060                     func(cplayer, cunit *server.Object)
	Nox_xxx_playerGetPossess_4DDF30                       func(cplayer *server.Object) *server.Object
	EnterObserverMode_4E6860                              func(player *server.Player, showJumpPrompt, forceEntry int) int
	LeaveObserverMode_4E6AA0                              func(player *server.Player)
	Nox_xxx_playerObserveMonster_4DDE80                   func(cplayer, cunit *server.Object)
	MergeMapScriptFiles_541670                            func(previousPath, currentPath, destinationPath *byte) int
	Nox_script_shouldReadMoreXxx                          func(builtin asm.Builtin) bool // GAME.EXE 00542904 checks for a trailing callback operand.
	Nox_script_shouldReadEvenMoreXxx                      func(builtin asm.Builtin) bool // GAME.EXE 0054297F checks for the SetDialog opening callback operand.
	Nox_mapToGameFlags                                    func(v int) noxflags.GameFlag
	MatchTimerExpired_40A1A0                              func() int
	Nox_xxx_collideHarpoon_4EB6A0                         func(bolt *server.Object, target *server.Object, collision *types.Pointf)
	Nox_xxx_updateHarpoon_54F380                          func(bolt *server.Object)
	Nox_xxx_spellTitle_424930                             func(ind int) (string, bool)
	Nox_xxx_spellDescription_424A30                       func(ind int) (string, bool)
	Nox_xxx_spellIcon_424A90                              func(ind int) unsafe.Pointer
	Nox_xxx_spellIconHighlight_424AB0                     func(ind int) unsafe.Pointer
	Nox_xxx_createSpellFly_4FDDA0                         func(*server.Object, *server.Object, spell.ID) *server.Object
	Nox_xxx_collide_4FDF90                                func(*server.Object, *server.Object)
	Nox_xxx_unused_4FE060                                 func(uint32, uint32) int32
	Nox_xxx_spellWallCreate_4FFA90                        func(sp *server.DurSpell) int
	Nox_xxx_spellWallUpdate_500070                        func(sp *server.DurSpell) int
	Nox_xxx_spellWallDestroy_500080                       func(sp *server.DurSpell)
	QueueCoopAbility_4FC670                               func(abilityID int32) int32
	ExecutePlayerAbility_4FBB70                           func(unit *server.Object, ability int)
	DisableActiveAbility_4FC300                           func(unit *server.Object, ability int32)
	AbilityDisplayName_425260                             func(abilityID int) string
	AbilityCooldownFrames_4252D0                          func(abilityID int) int
	AbilityDescription_4252F0                             func(ability int) (string, bool)
	AbilityIcon_425310                                    func(abilityID, variant int) noxrender.ImageHandle
	FirstLoadedAbility_425330                             func() int
	NextLoadedAbility_425350                              func(previousAbility int) int
	AbilityFlags_425450                                   func(ability int) int
	ReportAbilityCooldownState_4D8100                     func(unit *server.Object, ability server.Ability, ready byte)
	Nox_xxx_spellCastByPlayer_4FEEF0                      func()
	Nox_xxx_updateSprings_5113A0                          func()
	Nox_xxx_gameSetAudioFadeoutMb_501AC0                  func(v int)
	Nox_xxx_unitUpdateMonster_50A5C0                      func(monster *server.Object)
	Nox_xxx_monsterCreateFn_54C480                        func(u *server.Object)
	Nox_client_setVersion_409AE0                          func(v uint32)
	ApplySavedWallDirections_5004D0                       func()
	ApplyMagicWallDirections_5004F0                       func()
	ClearMagicWallRecipientBits_4FF990                    func(recipientMask uint32)
	TransferMagicWallSave_5000B0                          func(playerUnit *server.Object) int
	Nox_xxx_XFer_ReadShopItem_52A840                      func(item unsafe.Pointer, recordVersion int)
	Nox_xxx_XFer_WriteShopItem_52A5F0                     func(item unsafe.Pointer)
)
