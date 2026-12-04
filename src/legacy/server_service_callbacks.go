package legacy

import (
	"context"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
	"net/netip"
	"unsafe"
)

var (
	Nox_xxx_moveUpdateSpecial_517970                      func(obj *server.Object)
	WriteConfigLegacy                                     func(name string)
	Sub_57C490_2                                          func(key string)
	Sub_4E8310                                            func() unsafe.Pointer
	Sub_4E8320                                            func(teamID uint8) unsafe.Pointer
	Nox_xxx_GetEndgameDialog                              func() string
	GameGetPlayState                                      func() int
	Nox_xxx_serverHost_43B4D0                             func()
	Nox_xxx_netServerCmd_440950                           func(id byte, cmd string)
	ExecConsoleCmd                                        func(ctx context.Context, cmd string) bool
	NoxGameShowOptionsNative                              func() int
	Sub_41CC00                                            func(s string)
	Nox_xxx_playerSendMOTD_4DD140                         func(a1 ntype.PlayerInd)
	Nox_client_getChatMap_49FF40                          func() string
	Nox_xxx_mapSwitchLevel_4D12E0                         func(a1 bool)
	DecodeNativeClientPacket                              func(op netmsg.Op, data []byte) int
	Nox_client_getIntroScreenDuration_44E3B0              func() int
	Nox_client_getBriefDuration                           func() int
	Nox_game_exit_xxx2                                    func()
	Sub_470510                                            func()
	Sub_4703F0                                            func()
	Nox_xxx_cliDrawConnectedLoop_43B360                   func() int
	Nox_client_guiXxxDestroy_4A24A0                       func() int
	RequestClientQuit_4460C0                              func()
	GodModeController4EF500                               func(value uint32)
	Nox_exit                                              func(exitCode int)
	Nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode func(w, h, d *int)
	Sub_4AA9C0                                            func() int
	Nox_xxx_mapGenMakeInfo_4D5DB0                         func(p unsafe.Pointer)
	Nox_common_checkMapFile                               func(name string) error
	Nox_xxx_mapReadSection_426EA0                         func(a1 unsafe.Pointer, name string) (bool, error)
	Nox_xxx_mapWriteSectionsMB_426E20                     func(a1 unsafe.Pointer) int
	Sub_4A5E90_A                                          func()
	Nox_xxx_fireRingEffect_4E05B0                         func(a1 unsafe.Pointer, a2p, a3p, a4p *server.Object)
	Nox_xxx_blueFREffect_4E05F0                           func(a1 unsafe.Pointer, a2p, a3p, a4p *server.Object)
	NetworkLogPrint                                       func(str string)
	ClientSetServerHost                                   func(addr string)
	Nox_client_joinGame_438A90                            func() int
	SendXXX_5550D0                                        func(addr netip.AddrPort, data []byte) (int, error)
	Nox_xxx_netStatsMultiplier_4D9C20                     func(a1p *server.Object) int
	Sub_554240                                            func(a1 ntype.PlayerInd) int
	Nox_xxx_netOnPacketRecvCli_48EA70                     func(ind ntype.PlayerInd, buf *byte, sz int) int
	Sub_43C6E0                                            func() int
	Sub_43CF40                                            func()
	Sub_43CF70                                            func()
	Nox_netlist_addToMsgListSrv                           func(ind ntype.PlayerInd, buf []byte) bool
	Nox_xxx_checkSummonedCreaturesLimit_500D70            func(u *server.Object, ind int32) bool
	Nox_xxx_unitDoSummonAt_5016C0                         func(typID int32, pos *types.Pointf, owner *server.Object, dir uint8) *server.Object
	Sub_4E71F0                                            func(obj *server.Object)
	Nox_bomberDead_54A150                                 func(obj *server.Object) int
	Nox_xxx_collideGlyph_4E9A00                           func(obj, obj2 *server.Object, collision unsafe.Pointer)
	Nox_xxx_collideDeathBall_4E9E90                       func(a1, a2 *server.Object, pos *types.Pointf)
	Nox_xxx_castCounterSpell_52BBB0                       func(cspl spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int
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
	UpdatePlayer_4F8100                                   func(up *server.Object)
	Nox_xxx_updatePixie_53CD20                            func(cobj *server.Object)
	Nox_xxx_updatePlayerObserver_4E62F0                   func(a1p *server.Object)
	UpdateProjectileLifetime_53AC10                       func(a1 *server.Object)
	Nox_xxx_updateDeathBall_53D080                        func(a1 *server.Object)
	Nox_xxx___mkgmtime_538280                             func(a1 *server.Object)
	Nox_xxx_playerDisconnByPlrID_4DEB00                   func(id ntype.PlayerInd)
	Nox_xxx_playerCallDisconnect_4DEAB0                   func(ind ntype.PlayerInd, v int8)
	Nox_xxx_playerCameraUnlock_4E6040                     func(cplayer *server.Object)
	Nox_xxx_playerCameraFollow_4E6060                     func(cplayer, cunit *server.Object)
	Nox_xxx_playerGetPossess_4DDF30                       func(cplayer *server.Object) *server.Object
	Nox_xxx_playerGoObserver_4E6860                       func(pl *server.Player, a2 int, a3 int) int
	Nox_xxx_playerLeaveObserver_0_4E6AA0                  func(pl *server.Player)
	Nox_xxx_playerObserveMonster_4DDE80                   func(cplayer, cunit *server.Object)
	MergeMapScriptFiles_541670                            func(previousPath, currentPath, destinationPath *byte) int
	Nox_script_shouldReadMoreXxx                          func(fi asm.Builtin) bool
	Nox_script_shouldReadEvenMoreXxx                      func(fi asm.Builtin) bool
	Nox_mapToGameFlags                                    func(v int) noxflags.GameFlag
	Sub_40A1A0                                            func() int
	Nox_xxx_collideHarpoon_4EB6A0                         func(a1c *server.Object, a2c *server.Object, collision *types.Pointf)
	Nox_xxx_updateHarpoon_54F380                          func(a1c *server.Object)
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
	Sub_4FC670                                            func(value int32) int32
	Nox_xxx_playerExecuteAbil_4FBB70                      func(cu *server.Object, a2 int)
	Sub_4FC300                                            func(cu *server.Object, a2 int32)
	Nox_xxx_abilityGetName_0_425260                       func(ca int) string
	Nox_xxx_abilityCooldown_4252D0                        func(ca int) int
	Sub_4252F0                                            func(ca int) string
	Nox_xxx_spellGetAbilityIcon_425310                    func(abil, icon int) noxrender.ImageHandle
	Nox_xxx_bookFirstKnownAbil_425330                     func() int
	Nox_xxx_bookNextKnownAbil_425350                      func(a1 int) int
	Sub_425450                                            func(a1 int) int
	Nox_xxx_netAbilRepotState_4D8100                      func(a1 *server.Object, a2 server.Ability, a3 byte)
	Nox_xxx_spellCastByPlayer_4FEEF0                      func()
	Nox_xxx_updateSprings_5113A0                          func()
	Nox_xxx_gameSetAudioFadeoutMb_501AC0                  func(v int)
	Nox_xxx_unitUpdateMonster_50A5C0                      func(a1 *server.Object)
	Nox_xxx_monsterCreateFn_54C480                        func(u *server.Object)
	Nox_client_setVersion_409AE0                          func(v uint32)
	SelectMapgenWallDefinition_526CA0                     func(a1 string) int
	ApplySavedWallDirections_5004D0                       func()
	ApplyMagicWallDirections_5004F0                       func()
	ClearMagicWallRecipientBits_4FF990                    func(a1 uint32)
	TransferMagicWallSave_5000B0                          func(a1 *server.Object) int
	Nox_xxx_XFer_ReadShopItem_52A840                      func(a1 unsafe.Pointer, a2 int)
	Nox_xxx_XFer_WriteShopItem_52A5F0                     func(a1 unsafe.Pointer)
)
