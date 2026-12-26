package legacy

import "unsafe"

func MapgenPlacementOrdinal_97CB44() int {
	return int(legacyWords.mapgenPlacementOrdinal_97CB44)
}

func SetLegacyFontCount_69BAD0(count int) {
	legacyWords.legacyFontCount_69BAD0 = legacyUint32(count)
}

// ResetScanlineSpanStats_49B3C0 clears the PixelSpan list counters set by
// GAME.EXE 0049AEE0, which walks one list for each display scanline.
func ResetScanlineSpanStats_49B3C0() {
	legacyWords.scanlineTotalSpanCount_7122C8 = 0
	legacyWords.scanlineMaxSpanCount_7122CC = 0
	legacyWords.scanlineCurrentSpanCount_7122C4 = 0
	legacyWords.scanlineWithMostSpans_7122B8 = 0
}

func SetFloorTexturesRequired_6F7A58(v int) {
	legacyWords.floorTexturesRequired_6F7A58 = legacyUint32(v)
}

func FadeObjectsPtr_59ABC4() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.fadeObjects_59ABC4))
}

func Get_nox_client_translucentFrontWalls_805844_ptr() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.nox_client_translucentFrontWalls_805844))
}

func Get_nox_client_highResFrontWalls_80820_ptr() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.nox_client_highResFrontWalls_80820))
}

func Get_nox_client_highResFloors_154952_ptr() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.nox_client_highResFloors_154952))
}

func SetQuestObserverRecoveryFrame_4D7140(frame uint32) {
	legacyWords.questObserverRecoveryAfterFrame_750444 = legacyUint32(frame)
}

// QuestObserverRecoveryAfterFrame returns the deadline read at GAME.EXE 004D7150.
func QuestObserverRecoveryAfterFrame() uint32 {
	return uint32(legacyWords.questObserverRecoveryAfterFrame_750444)
}

func WOLServerRecordReady_43AF30() uint32 {
	return uint32(clientUIWords.wolServerRecordReady_69B560)
}

func SetWOLServerRecordReady_69B560(ready uint32) {
	clientUIWords.wolServerRecordReady_69B560 = ready
}

func LobbyServerResultCount_69B584() int {
	return int(legacyWords.lobbyServerResultCount_69B584)
}

func LobbyJoinPending_69B558() int {
	return int(clientItemStorageNative.lobbyJoinPending_69B558)
}

func SetLobbyJoinPending_69B558(v int) {
	clientItemStorageNative.lobbyJoinPending_69B558 = uint32(v)
}

func LobbySelectedRegion_59C574() int {
	return int(legacyWords.lobbySelectedRegion_59C574)
}

func LobbyListMode_59C570() int {
	return int(legacyWords.lobbyListMode_59C570)
}

func SetLobbyListMode_59C570(mode int) {
	legacyWords.lobbyListMode_59C570 = legacyUint32(mode)
}

func LobbyHostSelectionActive_69B55C() int {
	return int(clientUIWords.lobbyHostSelectionActive_69B55C)
}

func WOLReconnectScheduled_655510() int {
	return int(legacyWords.wolReconnectScheduled_655510)
}

func WOLReconnectAttemptFrame_655518() int {
	return int(legacyWords.wolReconnectAttemptFrame_655518)
}

func MusicVolumeTimers_59DBEC() unsafe.Pointer {
	return clientAudioStorage.musicVolumeTimers_59DBEC
}

func Get_nox_client_translucentFrontWalls_805844() int {
	return int(legacyAddressableWords.nox_client_translucentFrontWalls_805844)
}

func Get_nox_client_highResFrontWalls_80820() int {
	return int(legacyAddressableWords.nox_client_highResFrontWalls_80820)
}

func Get_nox_client_highResFloors_154952() int {
	return int(legacyAddressableWords.nox_client_highResFloors_154952)
}

func FadeObjects_59ABC4() int {
	return int(legacyAddressableWords.fadeObjects_59ABC4)
}

func Get_nox_client_renderBubbles_80844() int {
	return int(clientUIWords.renderMeterBubbles_59ABCC)
}

func RenderMeterBubblesPtr_59ABCC() *uint32 {
	return &clientUIWords.renderMeterBubbles_59ABCC
}

func Get_nox_server_sanctuaryHelp_54276() int {
	return int(legacyWords.nox_server_sanctuaryHelp_54276)
}

func Get_nox_server_sendMotd_108752() int {
	return int(legacyWords.nox_server_sendMotd_108752)
}

func ServerConnectionType_5D53A0() int {
	return int(legacyWords.serverConnectionType_5D53A0)
}

func MusicInitialized_69BA68() int {
	return int(clientAudioStorage.musicInitialized_69BA68)
}

func MusicEnabledFlag_59DBE4() int {
	return int(clientAudioStorage.musicEnabled_59DBE4)
}

func MusicUsingCDInstallPath_59DBE8() int {
	return int(clientAudioStorage.musicUsingCDInstallPath_59DBE8)
}

func MusicPlaybackPhase_69BA70() int {
	return int(clientAudioStorage.musicPlaybackPhase_69BA70)
}

func ClientMapInfoOverlayEnabled_69A914() int {
	return int(legacyWords.clientMapInfoOverlayEnabled_69A914)
}

func FloorTexturesRequired_6F7A58() int {
	return int(legacyWords.floorTexturesRequired_6F7A58)
}

func FloorBufferDirty_6F7A78() int {
	return int(legacyWords.floorBufferDirty_6F7A78)
}

func FloorBufferWrapY_973CCC() int {
	return int(int32(legacyWords.floorBufferWrapY_973CCC))
}

func FloorBufferWorldY_973CBC() int {
	return int(int32(legacyWords.floorBufferWorldY_973CBC))
}

func FloorBufferWrapX_973CC8() int {
	return int(int32(legacyWords.floorBufferWrapX_973CC8))
}

func FloorBufferWorldX_973CB8() int {
	return int(int32(legacyWords.floorBufferWorldX_973CB8))
}

func WOLPrivateTeamID_85DC54() int {
	return int(legacyWords.wolPrivateTeamID_85DC54)
}

func SecretWallListHead_611C3C() unsafe.Pointer {
	return worldOwnerStorage.secret_wall_head
}

// MapChangeFrame_6F9838 is the previous accepted map change's local frame.
// GAME.EXE reads it at PE32 file offset 0x091A0F.
func MapChangeFrame_6F9838() int {
	return int(legacyWords.mapChangeFrame_6F9838)
}

// Deprecated: Use MapChangeFrame_6F9838.
func Get_dword_5d4594_1200804() int {
	return MapChangeFrame_6F9838()
}

func WorldDrawSuppressed_85B7C4() int {
	return int(legacyWords.worldDrawSuppressed_85B7C4)
}

func WOLReconnectLoginInProgress_655514() int {
	return int(legacyWords.wolReconnectLoginInProgress_655514)
}

func WOLStateWord_655408() int {
	return int(clientUIWords.wolState_655408)
}

func TimedPauseDeadline_611CF4() int {
	return int(legacyAddressableWords.timedPauseDeadline_611CF4)
}

func ClientRenderReady_69D774() int {
	return int(legacyWords.clientRenderReady_69D774)
}

func InventoryQuestLevel_6D4A88() int {
	return int(legacyWords.inventoryQuestLevel_6D4A88)
}

func HorizontalSpriteClipPending_973F30() int {
	return int(legacyWords.horizontalSpriteClipPending_973F30)
}

// QuestStartOverlayActive_750424 is the original screen flag read by the
// GUI, minimap and world draws at 0043E70F, 004738E0 and 004759E5.
func QuestStartOverlayActive_750424() int {
	return int(legacyWords.questStartOverlayActive_750424)
}

// Deprecated: Use QuestStartOverlayActive_750424.
func Get_nox_client_gui_flag_1556112() int { return QuestStartOverlayActive_750424() }

func SetScriptWideStringCount_75AE20(count int) {
	worldWordStorage.scriptWideStringCount_75AE20 = uint32(count)
}

func WOLState_41E2F0() int {
	return int(clientUIWords.wolState_655408)
}

func GetMoverTypeIndex_81B128() int {
	return int(legacyWords.moverTypeIndex_81B128)
}

func SetMoverTypeIndex_81B128(typeIndex int) {
	legacyWords.moverTypeIndex_81B128 = legacyUint32(typeIndex)
}

func SetCoopPickupCount_81B134(v int) {
	legacyWords.coopPickupCount_81B134 = legacyInt32(v)
}

func CoopPickupCount_81B134() int {
	return int(legacyWords.coopPickupCount_81B134)
}

func SetCoopCarryLimitWarned_81B138(v int) {
	legacyWords.coopCarryLimitWarned_81B138 = legacyUint32(v)
}

func CoopCarryLimitWarned_81B138() uint32 {
	return uint32(legacyWords.coopCarryLimitWarned_81B138)
}

func SetLobbyRefreshDeferred_69B594(v int) {
	legacyWords.lobbyRefreshDeferred_69B594 = legacyInt32(v)
}

func SetLobbyServerResultCount_69B584(v int) {
	legacyWords.lobbyServerResultCount_69B584 = legacyUint32(v)
}

func SetLobbyServerInfoOpen_69B564(v int) {
	legacyWords.lobbyServerInfoOpen_69B564 = legacyUint32(v)
}

func SetLobbyHostSelectionActive_69B55C(v int) {
	clientUIWords.lobbyHostSelectionActive_69B55C = uint32(v)
}

func SetLobbySelectedRegion_59C574(v int) {
	legacyWords.lobbySelectedRegion_59C574 = legacyInt32(v)
}

func SetWOLStateWord_655408(v int) {
	clientUIWords.wolState_655408 = uint32(v)
}

func SetWOLServiceCallsDisabled_5D707C(v int) {
	worldWordStorage.wolServiceCallsDisabled_5D707C = uint32(v)
}

func SetWorldDrawSuppressed_85B7C4(value int) {
	legacyWords.worldDrawSuppressed_85B7C4 = legacyUint32(value)
}

func SetBriefingNarrationEnabled_69F48C(enabled int) {
	legacyWords.briefingNarrationEnabled_69F48C = legacyUint32(enabled)
}

func SetClientRenderReady_69D774(ready int) {
	legacyWords.clientRenderReady_69D774 = legacyUint32(ready)
}

func SetFloorBufferDirty_6F7A78(v int) {
	legacyWords.floorBufferDirty_6F7A78 = legacyUint32(v)
}

func SetImportantRecipientMask_85B404(v uint32) {
	legacyAddressableWords.importantRecipientMask_85B404 = uint32(v)
}

// SetQuestStartOverlayActive_750424 sets the full DWORD used at Quest start
// (PE32 0x0D7082) and cleared during its result and briefing packets.
func SetQuestStartOverlayActive_750424(active int) {
	legacyWords.questStartOverlayActive_750424 = legacyUint32(active)
}

// Deprecated: Use SetQuestStartOverlayActive_750424.
func Set_nox_client_gui_flag_1556112(active int) { SetQuestStartOverlayActive_750424(active) }

func SetFloorBufferWorldX_973CB8(v int) {
	legacyWords.floorBufferWorldX_973CB8 = legacyUint32(v)
}

func SetFloorBufferWorldY_973CBC(v int) {
	legacyWords.floorBufferWorldY_973CBC = legacyUint32(v)
}

func SetFloorBufferCellLeft_973CC0(v int) {
	legacyWords.floorBufferCellLeft_973CC0 = legacyUint32(v)
}

func SetFloorBufferCellTop_973CC4(v int) {
	legacyWords.floorBufferCellTop_973CC4 = legacyUint32(v)
}

func SetFloorBufferWrapX_973CC8(v int) {
	legacyWords.floorBufferWrapX_973CC8 = legacyUint32(v)
}

func SetFloorBufferWrapY_973CCC(v int) {
	legacyWords.floorBufferWrapY_973CCC = legacyUint32(v)
}

func SetHorizontalSpriteClipPending_973F30(v int) {
	legacyWords.horizontalSpriteClipPending_973F30 = legacyUint32(v)
}

func SetTimedPauseDeadline_611CF4(v int) {
	legacyAddressableWords.timedPauseDeadline_611CF4 = uint32(v)
}

func SetMusicInitialized_69BA68(initialized int) {
	clientAudioStorage.musicInitialized_69BA68 = uint32(initialized)
}

func SetMusicPlaybackPhase_69BA70(phase int) {
	clientAudioStorage.musicPlaybackPhase_69BA70 = uint32(phase)
}

func Set_nox_client_translucentFrontWalls_805844(v int) {
	legacyAddressableWords.nox_client_translucentFrontWalls_805844 = uint32(v)
}

func Set_nox_client_highResFrontWalls_80820(v int) {
	legacyAddressableWords.nox_client_highResFrontWalls_80820 = uint32(v)
}

func Set_nox_client_highResFloors_154952(v int) {
	legacyAddressableWords.nox_client_highResFloors_154952 = uint32(v)
}

func SetFadeObjects_59ABC4(v int) {
	legacyAddressableWords.fadeObjects_59ABC4 = uint32(v)
}

func Set_nox_client_renderBubbles_80844(v int) {
	clientUIWords.renderMeterBubbles_59ABCC = uint32(v)
}

func Set_nox_server_sanctuaryHelp_54276(v int) {
	legacyWords.nox_server_sanctuaryHelp_54276 = legacyUint32(v)
}

func Set_nox_server_sendMotd_108752(v int) {
	legacyWords.nox_server_sendMotd_108752 = legacyUint32(v)
}

func SetServerConnectionType_5D53A0(v int) {
	legacyWords.serverConnectionType_5D53A0 = legacyUint32(v)
}

func SetLightGridOriginX_85B7C8(v int) {
	legacyWords.lightGridOriginX_85B7C8 = legacyUint32(v)
}

func SetLightGridOriginY_85B7CC(v int) {
	legacyWords.lightGridOriginY_85B7CC = legacyUint32(v)
}

// SetMapChangeFrame_6F9838 records the local frame at acceptance, as GAME.EXE
// does at PE32 file offset 0x091A70.
func SetMapChangeFrame_6F9838(frame uint32) {
	legacyWords.mapChangeFrame_6F9838 = legacyUint32(frame)
}

// Deprecated: Use SetMapChangeFrame_6F9838.
func Set_dword_5d4594_1200804(frame uint32) {
	SetMapChangeFrame_6F9838(frame)
}

func SetClientNameChangeNoticePending_6F9854(v int) {
	clientGameSettingsState(activeGameSettingsWorld()).NameNoticePending_6F9854 = uint32(v)
}

func SetSpellGestureQueueHeadPE32_75391C(headWord int) {
	legacyWords.spellGestureQueueHeadPE32_75391C = legacyUint32(headWord)
}

func FloorStampPass_5ACD44() uint32 {
	return uint32(legacyAddressableWords.floorStampPass_5ACD44)
}

func AdvanceFloorStampPass_5ACD44() {
	legacyAddressableWords.floorStampPass_5ACD44++
}

func IncrementCoopPickupCount_81B134() {
	legacyWords.coopPickupCount_81B134++
}

func Inc_nox_wol_server_result_cnt_815088() {
	legacyWords.lobbyServerResultCount_69B584++
}

func ImportantRecipientMaskPtr_85B404() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.importantRecipientMask_85B404))
}

func SetNPCDialogActive_6E6A54(active int) {
	clientUIWords.npcDialogActive_6E6A54 = uint32(active)
}

func ClientHighlightColor_853BAC() uint32 {
	return uint32(worldWordStorage.clientHighlightColor_853BAC)
}

func ClientHighlightColorPtr_853BAC() *uint32 {
	return &worldWordStorage.clientHighlightColor_853BAC
}

func SetClientHighlightColor_853BAC(color uint32) {
	worldWordStorage.clientHighlightColor_853BAC = uint32(color)
}
