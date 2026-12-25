package opennox

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func init() {
	legacy.WriteConfigLegacy = writeLegacyConfigOrLog
	legacy.SetRandomMapNameFromDebugValue_57C490 = setRandomMapNameFromDebugValue_57C490
	legacy.Nox_thing_debug_draw = nox_thing_debug_draw
	legacy.Nox_thing_particle_draw = drawParticleDrawable_4AFE80
	legacy.UpdateGameBallStatus_4E8290 = updateGameBallStatus_4E8290
	legacy.UpdateTeamFlagStatus_4E82C0 = updateTeamFlagStatus_4E82C0
	legacy.GameBallStatusPointer_4E8310 = func() unsafe.Pointer { return unsafe.Pointer(gameBallStatusPointer_4E8310()) }
	legacy.TeamFlagStatusPointer_4E8320 = func(teamID uint8) unsafe.Pointer { return unsafe.Pointer(teamFlagStatusPointer_4E8320(teamID)) }
	legacy.Nox_client_parseConfigHotkeysLine_42CF50 = parseConfigHotkeysLine_42CF50
	legacy.Nox_client_getIntroScreenDuration_44E3B0 = nox_client_getIntroScreenDuration_44E3B0
	legacy.Nox_client_getBriefDuration = nox_client_getBriefDuration
	legacy.Nox_game_exit_xxx2 = nox_game_exit_xxx2
	legacy.ShowRoundEndRankView_470510 = showRoundEndRankView_470510
	legacy.CycleRankView_4703F0 = cycleRankView_4703F0
	legacy.Nox_xxx_cliDrawConnectedLoop_43B360 = finishLobbyGameJoin_43B360
	legacy.Nox_client_guiXxxDestroy_4A24A0 = destroyMenuShell_4A24A0
	legacy.RequestClientQuit_4460C0 = requestClientQuit_4460C0
	legacy.CreateMenuSlideAnimation_43C5B0 = createMenuSlideAnimation_43C5B0
	legacy.SetMenuShellActive_69B5B0 = setMenuShellActive_69B5B0
	legacy.Nox_client_onClientStatusA = nox_client_onClientStatusA
	legacy.Nox_client_setRenderGUI = nox_client_setRenderGUI
	legacy.Nox_client_getRenderGUI = nox_client_getRenderGUI
	legacy.Nox_gui_console_flagXxx_451410 = guiConsoleVisible_451410
	legacy.Nox_gui_console_Hide_4512B0 = hideGUIConsole_4512B0
	legacy.Nox_xxx_gLoadImg = loadNamedImage_42F970
	legacy.Nox_xxx_gLoadAnim = findImageResource_42FA20
	legacy.OpenModalDialog_449A10 = NewDialogWindow
	legacy.OpenModalDialogWithText_449A10 = openModalDialogWithText_449A10
	legacy.SetModalDialogTitle_449E00 = setModalDialogTitle_449E00
	legacy.SetModalDialogText_449E30 = setModalDialogText_449E30
	legacy.ModalDialogEntryTextPointer_449E60 = modalDialogEntryTextPointer_449E60
	legacy.SetModalDialogFlags_449EA0 = setModalDialogFlags_449EA0
	legacy.CancelModalDialog_44A4E0 = cancelModalDialog_44A4E0
	legacy.RestoreModalDialog_44A4B0 = restoreModalDialog_44A4B0
	legacy.SetModalDialogFont_44A360 = setModalDialogFont_44A360
	legacy.UpdateFPSCounterVisibility_4706C0 = func(requestShow int) {
		noxClient.guiFPS.updateFPSCounterVisibility_4706C0(requestShow)
	}
	legacy.MinimapVisible_473670 = minimapVisible_473670
	legacy.ToggleMinimap_473610 = toggleMinimap_473610
	legacy.RefreshLobbyServerList_4378B0 = refreshLobbyServerList_4378B0
	legacy.CollectLobbyDiscoveryResults_438770 = collectLobbyDiscoveryResults_438770
	legacy.OpenLobbyDiscoverySocket_554B40 = openLobbyDiscoverySocket_554B40
	legacy.StopLobbyDiscovery_554D10 = stopLobbyDiscovery_554D10
	legacy.Nox_gui_menu_proc_ext = nox_gui_menu_proc_ext
	legacy.Nox_video_setMenuOptions = nox_video_setMenuOptions
	legacy.Nox_video_applyOptions = applyOptionsVideoMode
	legacy.SetBackButtonLabel_4A19F0 = setBackButtonLabel_4A19F0
	legacy.HandleGameInputOptionsEvent_4C3A90 = handleGameInputOptionsEvent_4C3A90
	legacy.HandleMenuInputOptionsEvent_4CBE70 = handleMenuInputOptionsEvent_4CBE70
	legacy.FinishOptionsMenuSlideOut_4AAA10 = finishOptionsMenuSlideOut_4AAA10
	legacy.Nox_new_window_from_file = nox_new_window_from_file
	legacy.LoadCoopAutosave_445B40 = loadCoopAutosave_445B40
	legacy.Nox_xxx_mapGenMakeInfo_4D5DB0 = populateGeneratedMapMetadata_4D5DB0
	legacy.ReadNamedMapMetadata_4CFE10 = func(name string, legacyStream bool) error {
		return readNamedMapMetadataInto_4CFE10(name, legacy.CurrentMapMetadata_974880(), legacyStream)
	}
	legacy.ReadMapSection_426EA0 = func(region *ntype.MapRegionCorners, sectionName string) (bool, error) {
		return dispatchMapSection_426EA0(cryptfile.Global(), region, sectionName, 0, nil, nil)
	}
	legacy.ReadPrefabMapSectionInWorld_426EA0 = func(mapFile *cryptfile.CryptFile, world *server.Server, region *ntype.MapRegionCorners, sectionName string) (bool, error) {
		return dispatchMapSection_426EA0(mapFile, region, sectionName, 0, world, nil)
	}
	legacy.MapgenHostForWorld = func(world *server.Server) legacy.Server {
		if world.ExtServer != nil {
			return (*Server)(world.ExtServer)
		}
		return nil
	}
	legacy.WriteMapSections_426E20 = writeMapSections_426E20
	legacy.NetworkLogPrint = networkLogPrint
	legacy.ClientSetServerHost = clientSetServerHost
	legacy.Nox_client_joinGame_438A90 = requestLobbyJoin_438A90
	legacy.Nox_xxx_moveUpdateSpecial_517970 = func(obj *server.Object) {
		noxServer.reindexObjectAfterMovement_517970(obj)
	}
	legacy.Nox_xxx_unitMove_4E7010 = func(unit *server.Object, position types.Pointf) {
		asObjectS(unit).SetPos(position)
	}
	legacy.Nox_mapToGameFlags = mapTypeFlagsToGameFlags_4CFF50
	legacy.MatchTimerExpired_40A1A0 = matchTimerExpired_40A1A0
	legacy.PlatformTicks = platformTicks
	legacy.Nox_ticks_reset_416D40 = nox_ticks_reset_416D40
	legacy.Nox_xxx_spellAwardAll1_4EFD80 = awardAllBeastGuides_4EFD80
	legacy.Nox_xxx_spellAwardAll2_4EFC80 = awardAllSpells_4EFC80
	legacy.Nox_xxx_spellAwardAll3_4EFE10 = awardAllWarriorAbilities_4EFE10
	legacy.Nox_xxx_spellTitle_424930 = spellTitle_424930
	legacy.Nox_xxx_spellDescription_424A30 = spellDescription_424A30
	legacy.Nox_xxx_spellIcon_424A90 = spellIcon_424A90
	legacy.Nox_xxx_spellIconHighlight_424AB0 = spellEnabledIcon_424AB0
	legacy.Nox_xxx_castSpellByUser_4FDD20 = castUserSpell_4FDD20
	legacy.Nox_xxx_createSpellFly_4FDDA0 = func(source, target *server.Object, spellID spell.ID) *server.Object {
		return noxServer.CreateSpellProjectile4FDDA0(source, target, spellID)
	}
	legacy.Nox_xxx_collide_4FDF90 = func(source, target *server.Object) {
		noxServer.CollisionEnchant4FDF90(source, target)
	}
	legacy.Nox_xxx_unused_4FE060 = func(firstMask, secondMask uint32) int32 {
		return noxServer.RandomSpell4FE060(firstMask, secondMask)
	}
	legacy.Nox_xxx_spellWallCreate_4FFA90 = func(sp *server.DurSpell) int {
		return noxServer.spells.walls.Create(sp)
	}
	legacy.Nox_xxx_spellWallUpdate_500070 = func(sp *server.DurSpell) int {
		return noxServer.spells.walls.Update(sp)
	}
	legacy.Nox_xxx_spellWallDestroy_500080 = func(sp *server.DurSpell) {
		noxServer.spells.walls.Destroy(sp)
	}
	legacy.Nox_xxx_spellCastByPlayer_4FEEF0 = func() {
		noxServer.spells.duration.process4FEEF0()
	}
	legacy.Nox_exit = nox_exit
	legacy.Nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode = queryGameVideoMode_43BEB0
	legacy.StartOptionsMenuSlideOut_4AA9C0 = startOptionsMenuSlideOut_4AA9C0
	legacy.Nox_server_questNextStageThreshold_4D74F0 = nox_server_questNextStageThreshold_4D74F0
	legacy.SoloQuestSelectionWord_4D6F30 = soloQuestSelectionWord_4D6F30
	legacy.Nox_netlist_addToMsgListSrv = nox_netlist_addToMsgListSrv
	legacy.Nox_client_setVersion_409AE0 = nox_client_setVersion_409AE0
	legacy.Nox_video_getCutSize_4766D0 = viewportCutPercent_4766D0
	legacy.Nox_video_setCutSize_4766A0 = setViewportCutPercent_4766A0
	legacy.Nox_video_setGammaSlider = nox_video_setGammaSlider
	legacy.Sub_43BE50_get_video_mode_id = currentVideoModeID_43BE50
	legacy.Get_video_mode_string = get_video_mode_string
	legacy.Nox_getBackbufWidth = nox_getBackbufWidth
	legacy.Nox_getBackbufHeight = nox_getBackbufHeight
	legacy.Nox_video_getFullScreen = nox_video_getFullScreen
	legacy.Nox_video_setFullScreen = nox_video_setFullScreen
	legacy.SetVideoMaxSize_430C30 = setVideoMaxSize_430C30
	legacy.VideoGetMaxSize = videoGetMaxSize
	legacy.Nox_video_callCopyBackBuffer_4AD170 = nox_video_callCopyBackBuffer_4AD170
	legacy.Nox_getBackbufferPitch = nox_getBackbufferPitch
	legacy.Nox_client_clearScreen_440900 = nox_client_clearScreen_440900
	legacy.Nox_draw_setCutSize_476700 = resizeGameplayViewport_476700
	legacy.Nox_xxx_GetEndgameDialog = campaignEndingNarration_578D80
	legacy.GameGetPlayState = gameGetPlayState
	legacy.GodModeController4EF500 = serverSetGod4EF500
	legacy.Nox_xxx_serverHost_43B4D0 = startNetworkHostOrJoinFromLobby_43B4D0
	legacy.Nox_xxx_netServerCmd_440950 = sendServerConsoleCommand_440950
	legacy.ExecConsoleCmd = execConsoleCmd
	legacy.UseSoloSaveMap_4DB250 = useSoloSaveMap_4DB250
	legacy.SetRestoreSoloMapPending_4DB220 = setRestoreSoloMapPending_4DB220
	legacy.RestoreSoloMapPending_4DB240 = restoreSoloMap_4DB240
	legacy.Nox_xxx_gameSetWallsDamage_4E25A0 = setWallDamageEnabled_4E25A0
	legacy.GetDoDamageWalls = func() bool {
		return wallDamageEnabled_5B8198
	}
	legacy.Nox_video_inFadeTransition_44E0D0 = nox_video_inFadeTransition_44E0D0
	legacy.BackFromServerBrowser_4373A0 = backFromServerBrowser_4373A0
	legacy.OpenAudioContextDriver_43EA20 = openAudioContextDriver_43EA20
	legacy.ShutdownAILServices_43E9F0 = shutdownAILServices_43E9F0
	legacy.InitializeAudioDevice_43E940 = initializeAudioDevice_43E940
	legacy.EndAudioVoiceSample_43EFD0 = endAudioVoiceSample_43EFD0
	legacy.CloseDigitalAudioDriver_43EC10 = closeDigitalAudioDriver_43EC10
	legacy.DigitalAudioDriver_43F130 = digitalAudioDriver_43F130
	legacy.StartAudioVoiceSample_43ED00 = startAudioVoiceSample_43ED00
	legacy.ApplyAudioVoiceMix_43F060 = applyAudioVoiceMix_43F060
	legacy.AllocateAudioVoiceSample_43EC30 = allocateAudioVoiceSample_43EC30
	legacy.FreeAudioVoiceSample_43ECB0 = freeAudioVoiceSample_43ECB0
	legacy.AudioBankRecordNative = audioBankIndexEntry_4866D0
	legacy.AudioBankLookupNative = lookupAudioBankEntry_486A10
	legacy.AudioBankSelectNative = selectAudioBankEntry_486B60
	legacy.AudioBankReadNative = readAudioBankEntry_486DB0
	legacy.AudioBankCloseReadNative = closeAudioBankRead_486E00
	legacy.AudioBankRemainingNative = audioBankRemainingNative
	legacy.Nox_xxx_updateSprings_5113A0 = updateSprings_5113A0
	legacy.CountOwnedObjectsOfType_4E7C80 = countOwnedObjectsOfType_4E7C80
	legacy.Nox_xxx_inventoryCountObjects_4E7D30 = countInventoryObjectsByType_4E7D30
	legacy.UpdatePlayer_4F8100 = updatePlayer_4F8100
	legacy.Nox_xxx_updatePixie_53CD20 = updatePixie_53CD20
	legacy.Nox_xxx_updatePlayerObserver_4E62F0 = updatePlayerObserver_4E62F0
	legacy.UpdateProjectileLifetime_53AC10 = updateProjectileLifetime_53AC10
	legacy.Nox_xxx_updateDeathBall_53D080 = updateDeathBall_53D080
	legacy.Nox_xxx_collideDeathBall_4E9E90 = collideDeathBall_4E9E90
	legacy.CastCounterspell_52BBB0 = castCounterspell_52BBB0
	legacy.ReflectSpellMissile_52BE40 = reflectSpellMissile_52BE40
	legacy.HasModalDialog_44A4A0 = hasModalDialogLegacy_44A4A0
	legacy.SaveMapObjectAndInventory_51DF90 = writeMapObjectAndInventory_51DF90
	legacy.Nox_xxx_XFer_ReadShopItem_52A840 = readShopItem_52A840
	legacy.Nox_xxx_XFer_WriteShopItem_52A5F0 = writeShopItem_52A5F0
	legacy.QueueCoopAbility_4FC670 = queueCoopAbility_4FC670
	legacy.ExecutePlayerAbility_4FBB70 = executePlayerAbility_4FBB70
	legacy.ResetUnitAbility_4FC0B0 = resetUnitAbility_4FC0B0
	legacy.CancelUnitAbilities_4FC180 = cancelUnitAbilities_4FC180
	legacy.DisableActiveAbility_4FC300 = disableActiveAbility_4FC300
	legacy.AbilityDisplayName_425260 = abilityDisplayName_425260
	legacy.AbilityCooldownFrames_4252D0 = abilityCooldownFrames_4252D0
	legacy.AbilityDescription_4252F0 = abilityDescription_4252F0
	legacy.AbilityIcon_425310 = abilityIcon_425310
	legacy.FirstLoadedAbility_425330 = firstLoadedAbility_425330
	legacy.NextLoadedAbility_425350 = nextLoadedAbility_425350
	legacy.AbilityFlags_425450 = abilityFlags_425450
	legacy.ReportAbilityCooldownState_4D8100 = reportAbilityCooldownState_4D8100
	legacy.MergeMapScriptFiles_541670 = mergeMapScriptFiles_541670
	legacy.DrawSummonCommandPopup_4C26F0 = drawSummonCommandPopup_4C26F0
	legacy.StartMainMenuSlideOut_4A1D40 = startMainMenuSlideOut_4A1D40
	legacy.FinishBriefingFadeIn_44E320 = finishBriefingFadeIn_44E320
	legacy.FinishMainMenuSlideOut_4A1D80 = finishMainMenuSlideOut_4A1D80
	legacy.SetMainMenuLoadingTextHidden_4A24C0 = setMainMenuLoadingTextHiddenLegacy_4A24C0
	legacy.ShowMainMenu_4A1C00 = showMainMenuLegacy_4A1C00
	legacy.ShowServerBrowser_4379F0 = showServerBrowser_4379F0
	legacy.NoxGameShowOptionsNative = noxGameShowOptionsNative
	legacy.SetMenuAnimationState_43BE40 = setMenuAnimationState_43BE40
	legacy.MenuAnimationState_43BE30 = menuAnimationState_43BE30
	legacy.HandleMenuEscape_4A18E0 = handleLegacyMenuEscape_4A18E0
	legacy.ResetMapObjectTypeTOC_42BFB0 = resetMapObjectTypeTOC_42BFB0
	legacy.MapObjectTypeIndexForCode_42C2B0 = mapObjectTypeIndexForCode_42C2B0
	legacy.SetMapObjectTypeCode_42C310 = setMapObjectTypeCode_42C310
	legacy.MapObjectTypeCode_42C2E0 = mapObjectTypeCode_42C2E0
	legacy.MapObjectTypeCodeCount_42C300 = mapObjectTypeCodeCount_42C300
	legacy.BuildMapObjectTypeTOC_42BFE0 = buildMapObjectTypeTOC_42BFE0
	legacy.ObjectTypeNeedsServerInstance_4E3AD0 = func(typeIndex int) int {
		return objectTypeNeedsServerInstance_4E3AD0(noxServer.Server, typeIndex)
	}
	legacy.InitCharacterClothingColors_4A5E90 = initCharacterClothingColors_4A5E90
	legacy.ApplyFireRingModifier_4E05B0 = applyFireRingModifier_4E05B0
	legacy.ApplyBlueFireRingModifier_4E05F0 = applyBlueFireRingModifier_4E05F0
	legacy.ObjectTypeHasIcon_4E3B80 = func(typeIndex int) bool {
		return noxServer.Types.HasMapIcon_4E3B80(typeIndex)
	}
	legacy.Nox_savegame_rm = deleteCoopSaveSlot_4DBE10
	legacy.Nox_client_countPlayerFiles04_4DC7D0 = nox_client_countPlayerFiles04_4DC7D0
	legacy.CoopSaveRequested_4DB1B0 = coopSaveRequested_4DB1B0
	legacy.TryPickupItem_51BAD0 = tryPickupItem_51BAD0
	legacy.CoopSaveBusy_4DCC90 = coopSaveBusy_4DCC90
	legacy.CoopSaveExit_4DB1C0 = func() unsafe.Pointer { return unsafe.Pointer(coopSaveExit_4DB1C0()) }
	legacy.SetCoopExitMigrationPending_4DCBF0 = setCoopExitMigrationPending_4DCBF0
	legacy.ShutdownRequested_446180 = shutdownRequested_446180
	legacy.CanSaveOrUseCoopExit_4DCC10 = canSaveOrUseCoopExit_4DCC10
	legacy.SaveAndDisconnectQuestPlayer_4DCFB0 = saveAndDisconnectQuestPlayer_4DCFB0
	legacy.FinishQuestPlayerSaveTransfer_4DD0B0 = finishQuestPlayerSaveTransfer_4DD0B0
	legacy.MarkLegacyInputSlotFrame_4160D0 = markLegacyInputSlotFrame_4160D0
	legacy.LegacyInputSlotElapsed_4160F0 = legacyInputSlotElapsed_4160F0
	legacy.LegacyInputSlotFrameDiffers_416120 = legacyInputSlotFrameDiffers_416120
	legacy.ClearLegacyInputSlotFrame_416170 = clearLegacyInputSlotFrame_416170
	legacy.SetLegacyInputSlotFrame_416150 = setLegacyInputSlotFrame_416150
	legacy.Nox_xxx_keybind_nameByTitle_42E960 = keyByLocalizedTitle_42E960
	legacy.KeyTitleByCode_42EA00 = keyTitleByCode_42EA00
	legacy.Nox_xxx_bindevent_bindNameByTitle_42EA40 = bindingEventByLocalizedTitle_42EA40
	legacy.RefreshGameInputBindingLists_4C3B70 = refreshGameInputBindingLists_4C3B70
	legacy.RefreshMenuInputBindingLists_4CBBF0 = refreshMenuInputBindingLists_4CBBF0
	legacy.ResetClientInput_430140 = resetClientInput_430140
	legacy.Nox_xxx_playerDisconnByPlrID_4DEB00 = func(id ntype.PlayerInd) {
		noxServer.PlayerDisconnectByIndCode4(id)
	}
	legacy.Nox_xxx_playerCallDisconnect_4DEAB0 = func(ind ntype.PlayerInd, v int8) {
		noxServer.PlayerDisconnectByInd(ind, v)
	}
	legacy.Nox_xxx_playerCameraUnlock_4E6040 = playerCameraUnlock_4E6040
	legacy.Nox_xxx_playerCameraFollow_4E6060 = togglePlayerCameraTarget_4E6060
	legacy.Nox_xxx_playerGetPossess_4DDF30 = observedCreature_4DDF30
	legacy.EnterObserverMode_4E6860 = enterPlayerObserverMode_4E6860
	legacy.LeaveObserverMode_4E6AA0 = leavePlayerObserverMode_4E6AA0
	legacy.Nox_xxx_playerObserveClear_4DDEF0 = clearCreatureObservation_4DDEF0
	legacy.Nox_xxx_playerObserveMonster_4DDE80 = startCreatureObservation_4DDE80
	legacy.Nox_xxx_gameSetAudioFadeoutMb_501AC0 = setSoundFadeCutoff_501AC0
	legacy.Nox_xxx_unitUpdateMonster_50A5C0 = updateMonster_50A5C0
	legacy.FinishShutdown_446380 = finishShutdown_446380
	legacy.UpdateCameraCenter_435600 = updateCameraCenter_435600
	legacy.ApplyViewportRenderClip_437260 = applyViewportRenderClip_437260
	legacy.Get_nox_client_texturedFloors_154956 = get_nox_client_texturedFloors_154956
	legacy.ViewportScreenToWorld_473970 = viewportScreenToWorld_473970
	legacy.Nox_client_isConnected = nox_client_isConnected
	legacy.PickupDefault_4F31E0 = pickupDefault_4F31E0
	legacy.PickupFood_4F3350 = pickupFood_4F3350
	legacy.PickupUseItem_4F34D0 = pickupUseItem_4F34D0
	legacy.PickupTrap_4F3510 = pickupTrap_4F3510
	legacy.PickupTreasure_4F3580 = pickupTreasure_4F3580
	legacy.PickupAudioEventItem_4F3D50 = pickupAudioEventItem_4F3D50
	legacy.PickupTradableAnkh_4F3DD0 = pickupTradableAnkh_4F3DD0
	legacy.PickupOblivion_53A9C0 = pickupOblivion_53A9C0
	legacy.PickupPotion_4F37D0 = pickupPotion_4F37D0
	legacy.PickupGold_4F3A60 = pickupGold_4F3A60
	legacy.PickupAmmo_4F3B00 = pickupAmmo_4F3B00
	legacy.PickupSpellBook_4F3C60 = pickupSpellBook_4F3C60
	legacy.PickupAbilityBook_4F3CE0 = pickupAbilityBook_4F3CE0
	legacy.PlayerClassCanUseItem_57B3D0 = playerClassCanUseItem_57B3D0
	legacy.Nox_xxx_useMushroom_53ECE0 = useMushroom_53ECE0
	legacy.Nox_xxx_useCiderConfuse_53EF00 = drinkConfusingCider_53EF00
	legacy.Nox_xxx_useEnchant_53ED60 = useEnchantItem_53ED60
	legacy.Nox_xxx_useCast_53ED90 = useSpellCastingItem_53ED90
	legacy.Nox_xxx_useConsume_53EE10 = consumeFood_53EE10
	legacy.Nox_xxx_usePotion_53EF70 = drinkPotion_53EF70
	legacy.Nox_xxx_useWand_53F290 = useProjectileWand_53F290
	legacy.Nox_xxx_useWandCast_53F4F0 = castSpellFromWand_53F4F0
	legacy.Nox_xxx_useFireWand_53F670 = useFireWand_53F670
	legacy.ItemAllowedClassMask_57B370 = itemAllowedClassMask_57B370
	legacy.SetOptionsBackEnabled_4A1BE0 = setOptionsBackEnabled_4A1BE0
	legacy.ChangeWOLState_41E300 = changeWOLState_41E300
	legacy.StartCharacterSelectionSlideOut_4A50A0 = startCharacterSelectionSlideOut_4A50A0
	legacy.FinishCharacterSelectionSlideOut_4A50D0 = finishCharacterSelectionSlideOut_4A50D0
	legacy.FinishPlayerSelection_4A5104 = finishPlayerSelection_4A5104
	legacy.ResetScreenParticles_431510 = resetScreenParticles_431510
	legacy.HideCampaignSaveWindow_46D6F0 = hideCampaignSaveWindow_46D6F0
	legacy.SetCoopPaused_413A00 = setCoopPaused_413A00
	legacy.DismissActiveDialog_44A400 = dismissActiveDialog_44A400
	legacy.ShowCharacterSelection_4A4DB0 = showCharacterSelectionLegacy_4A4DB0
	legacy.ShowCampaignSaveWindow_46D580 = showCampaignSaveWindow_46D580
	legacy.FinishBriefingPlayback_450580 = finishBriefingPlayback_450580
	legacy.SetCoopSaveRequest_4DB170 = func(requested bool, exit unsafe.Pointer, delayFrames int) {
		setCoopSaveRequest_4DB170(requested, (*server.Object)(exit), delayFrames)
	}
	legacy.SetCoopSaveSlotName_4DB130 = setCoopSaveSlotName_4DB130
	legacy.Nox_xxx_harpoonBreakForPlr_537520 = breakPlayerHarpoon_537520
	legacy.Nox_xxx_collideHarpoon_4EB6A0 = collideHarpoonBolt_4EB6A0
	legacy.Nox_xxx_updateHarpoon_54F380 = updateHarpoonBolt_54F380
	legacy.SendLegacyServerPassword_5550D0 = sendLegacyServerPassword_5550D0
	legacy.Nox_xxx_netStatsMultiplier_4D9C20 = func(playerUnit *server.Object) int {
		return noxServer.SendPlayerStatMultipliers_4D9C20(playerUnit)
	}
	legacy.PlayerLatency_554240 = playerLatency_554240
	legacy.ReceiveClientDatagram_48EA70 = func(playerIndex ntype.PlayerInd, packet []byte) int {
		return noxClient.receiveClientDatagram_48EA70(playerIndex, packet)
	}
	legacy.DecodeNativeClientPacket = func(op netmsg.Op, data []byte) int {
		if noxClient != nil {
			if used, handled := noxClient.handleNativeClientPacket(op, data); handled {
				return used
			}
		}
		return -1
	}
	legacy.ClientConnectionResponsive_43C6E0 = clientConnectionResponsive_43C6E0
	legacy.FinishClientTimestampResync_43CF40 = dismissClientDisconnectDialog_43CF40
	legacy.RequestClientTimestampResync_43CF70 = openClientDisconnectDialog_43CF70
	legacy.Nox_xxx_checkSummonedCreaturesLimit_500D70 = canSummonCreature_500D70
	legacy.Nox_xxx_unitDoSummonAt_5016C0 = summonCreatureAt_5016C0
	legacy.DetonateGlyphOnUpdate_538280 = detonateGlyphOnUpdate_538280
	legacy.ExpireSpellProjectile_4E71F0 = expireSpellProjectile_4E71F0
	legacy.Nox_bomberDead_54A150 = handleBomberDeath_54A150
	legacy.GlyphDeath_54DF30 = glyphDeath_54DF30
	legacy.CollideGlyph_4E9A00 = collideGlyph_4E9A00
	legacy.SendServerPlayerSave_41CC00 = sendServerPlayerSave_41CC00
	legacy.SendMOTDToPlayer_4DD140 = sendMOTDToPlayer_4DD140
	legacy.Nox_xxx_playerSetState_4FA020 = setPlayerState_4FA020
	legacy.ApplySavedWallDirections_5004D0 = func(world *server.Server) {
		if host := mapWallSaveHost(world); host != nil {
			host.spells.walls.applyWallDirectionsForSave_5004D0()
		}
	}
	legacy.ApplyMagicWallDirections_5004F0 = func(world *server.Server) {
		if host := mapWallSaveHost(world); host != nil {
			host.spells.walls.restoreMagicWallDirections_5004F0()
		}
	}
	legacy.ClearMagicWallRecipientBits_4FF990 = func(recipientMask uint32) {
		noxServer.spells.walls.clearMagicWallRecipientBits_4FF990(recipientMask)
	}
	legacy.TransferMagicWallSave_5000B0 = func(playerUnit *server.Object) int {
		return noxServer.spells.walls.transferMagicWallSave_5000B0(cryptfile.Global(), playerUnit)
	}
	legacy.Nox_xxx_monsterCreateFn_54C480 = initializeMonsterFromDefinition_54C480
	legacy.SetOptionsButtonEnabled_4A1A40 = setOptionsButtonEnabled_4A1A40
	legacy.Nox_client_getChatMap_49FF40 = nox_client_getChatMap_49FF40
	legacy.Nox_xxx_soundPlayerDamageSound_5328B0 = Nox_xxx_soundPlayerDamageSound_5328B0
	legacy.Nox_xxx_soundDefaultDamageSound_532E20 = server.Nox_xxx_soundDefaultDamageSound_532E20
	legacy.Nox_thing_monster_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.DrawMonster(vp, dr)
	}
	legacy.Nox_thing_vector_animate_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.DrawAnimVector(vp, dr)
	}
	legacy.Nox_thing_animate_state_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.DrawAnimState(vp, dr)
	}
	legacy.Nox_thing_player_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.DrawPlayer(vp, dr)
	}
	legacy.Nox_thing_npc_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.DrawNPC(vp, dr)
	}
	legacy.ResetServerMapState_4D12E0 = func(preservationMode int32) {
		noxServer.resetServerMapState_4D12E0(preservationMode)
	}
	legacy.Nox_xxx_mapSwitchLevel_4D12E0 = func(preservePlayerState bool) {
		legacy.ResetServerMapState_4D12E0(int32(bool2int(preservePlayerState)))
	}
	legacy.NewButtonOrCheckbox = func(parent *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData) *gui.Window {
		return gui.NewButtonOrCheckboxRaw(noxClient.GUI, parent, status, px, py, w, h, draw)
	}
	legacy.PlaceInventoryItem_4F36F0 = placeInventoryItem_4F36F0
	legacy.PlaceInventoryItemRaw_4F36F0 = func(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
		return placeInventoryItemRaw_4F36F0(noxServer, owner, item, reportPickup, reportEquip)
	}
}
