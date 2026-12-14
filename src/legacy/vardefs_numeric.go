package legacy

// Address suffixes refer to the original GAME.EXE storage words.
var legacyWords = struct {
	serverOptionRulesNeedInit_5A6A78          legacyUint32 // GAME.EXE 0x459860 sets the rules initialization flag at teardown.
	inventoryTrayOffsetY_5A83F8               legacyUint32 // GAME.EXE 0x463745 sets the closed tray offset to -225.
	colorSelectionUseDefaults_5B0D7C          legacyUint32 // GAME.EXE 0x4A7A64 sets the default profile flag.
	plasmaCubicStepBits_5B30FC                legacyUint32
	plasmaSquaredStepBits_5B3100              legacyUint32
	itemAmountAnchorOffsetX_5B3CA0            legacyUint32 // GAME.EXE 0x4BFE93 uses the horizontal anchor offset.
	itemAmountAnchorOffsetY_5B3CA4            legacyUint32 // GAME.EXE 0x4BFE9F uses the vertical anchor offset.
	scriptObjectCacheNeedsInit_5C0DEC         legacyUint32 // GAME.EXE 0x511C50 checks it, 0x511D5A clears it.
	lobbyListMode_59C570                      legacyUint32
	lobbySelectedRegion_59C574                legacyInt32
	serverEquipmentFilterArmorSelected_6D3968 legacyUint32 // GAME.EXE 0x453163 selects armor rows and 0x4531C7 selects weapon rows.
	flagBallHUDActive_6D3A1C                  legacyUint32 // GAME.EXE 0x455FD6 marks the Flagball HUD active.
	quickbarOriginX_6D4190                    legacyUint32 // GAME.EXE 0x45E1EC stores the horizontal origin.
	quickbarOriginY_6D4194                    legacyUint32 // GAME.EXE 0x45E1F1 stores the vertical origin.
	trapQuickbarTargetY_6D4954                legacyUint32 // GAME.EXE 0x460007 reads the trap button slide target.
	inventoryClickColumn_6D4A58               legacyUint32 // GAME.EXE 0x465956 stores the clicked column.
	inventoryClickRow_6D4A5C                  legacyUint32 // GAME.EXE 0x465976 stores the clicked row.
	inventoryDropColumn_6D4A60                legacyUint32 // GAME.EXE 0x46542C stores the destination column.
	inventoryDropRow_6D4A64                   legacyUint32 // GAME.EXE 0x465449 stores the destination row.
	inventoryQuestLevel_6D4A88                legacyUint32 // GAME.EXE 0x465DE4 stores the received Quest level.
	inventoryDraggingEquippedItem_6D4A94      legacyUint32 // GAME.EXE 0x4647CE tests for a drag out of equipment.
	pendingReturnWeaponCode_6D7BF4            legacyUint32
	inventoryPanelScrollY_6D7C04              legacyUint32 // GAME.EXE 0x463644 reads the active panel scroll position.
	inventorySavedGridScrollY_6D7C08          legacyUint32 // GAME.EXE 0x46375F saves the inventory grid scroll position.
	inventorySavedJournalScrollY_6D7C0C       legacyUint32 // GAME.EXE 0x463771 saves the journal scroll position.
	cursorInteractionDepth_6E0150             legacyUint32 // GAME.EXE 004773A3 stores the best signed interaction depth.
	shopSellDialogActive_6E090C               legacyUint32 // GAME.EXE 0x479671 marks the sell prompt active.
	shopRepairDialogActive_6E0910             legacyUint32 // GAME.EXE 0x4797E3 marks the repair prompt active.
	floorTexturesRequired_6F7A58              legacyUint32
	floorBufferDirty_6F7A78                   legacyUint32
	voteWindowMode_6F8A90                     legacyUint32 // Selected topic or player list mode, stored at 0048CB58.
	selectedVotePlayerCount_6F8AA0            legacyUint32 // Current selected name count, cleared at 0048D14F.
	previousVotePlayerCount_6F8AA4            legacyUint32 // Previous name count copied at 0048D13A.
	questResetVoteSelected_6F8AA8             legacyUint32 // Current reset vote choice, stored by 0048D340.
	previousQuestResetVote_6F8AAC             legacyUint32 // Last reset vote choice used to send transitions at 0048D35B.
	clientGameSettingsChanged_6F9814          legacyUint32 // GAME.EXE 0x48F53A tests whether to show the settings change notice.
	blueSparkType_6F981C                      legacyUint32
	violetSparkType_6F9830                    legacyUint32 // GAME.EXE 00494FCE caches the VioletSpark drawable type.
	mapChangeFrame_6F9838                     legacyUint32
	clientNameChangeNoticePending_6F9854      legacyUint32 // GAME.EXE 0x491EBC marks the local player's name change.
	deathFeedDrawnRows_6FA40C                 legacyUint32 // GAME.EXE 004954D8 advances the drawn row index.
	scanlineWithMostSpans_7122B8              legacyUint32
	scanlineCurrentSpanCount_7122C4           legacyUint32
	scanlineTotalSpanCount_7122C8             legacyUint32
	scanlineMaxSpanCount_7122CC               legacyUint32
	orbRayType_712C9C                         legacyUint32
	lobbyMapGeometryLoaded_713250             legacyUint32
	effectYellowColor_715090                  legacyUint32 // GAME.EXE 004B650A stores RGB (255, 255, 0).
	effectBlueColor_715094                    legacyUint32 // GAME.EXE 004B6520 stores RGB (0, 0, 255).
	effectLightBlueColor_715098               legacyUint32 // GAME.EXE 004B6536 stores RGB (0, 200, 255).
	effectPaleYellowColor_7150B0              legacyUint32 // GAME.EXE 004B65BD stores RGB (255, 255, 100).
	plasmaDirectionYScratchBits_7151EC        legacyUint32
	plasmaSegmentCount_715BCC                 legacyUint32
	plasmaSegmentWriteIndex_715BD0            legacyUint32
	lightningCoreColor_715BE8                 legacyUint32
	lightningSubdivisionLimit_715BF4          legacyUint32
	lightningSecondSideColor_715BF8           legacyUint32
	lightningFirstSideColor_715BFC            legacyUint32
	lightningLineColor_715C0C                 legacyUint32
	lightningMidpointJitter_715C10            legacyUint32
	lightningCoreHaloColor_715C18             legacyUint32
	lightningSubdivisionDepth_715C20          legacyUint32
	summonImmobilePlantType_716E8C            legacyUint32 // GAME.EXE 004C2809 caches the CarnivorousPlant type for command availability.
	drawGhostType_716FC4                      legacyUint32 // GAME.EXE 004C4797 caches the Ghost drawable type.
	mapTransitionPending_74E680               legacyUint32
	questRegionCount_750434                   legacyUint32 // GAME.EXE 004D72DE stores the loaded map's Quest region count.
	questExitCountdownStart_75043C            legacyUint32 // GAME.EXE 004D71E4 stores the frame read by the exit timeout.
	questObserverRecoveryAfterFrame_750444    legacyUint32 // GAME.EXE 004D7144 sets the earliest recovery frame checked by 004D7150.
	joinInventoryFlagTypeID_752020            legacyUint32 // GAME.EXE 004DDE35 (PE32 file offset 0xDDE35) caches the Flag object type ID.

	respawnCrownType_7532B0              legacyUint32 // GAME.EXE 004EC73A caches the Crown type for item respawn.
	spellGestureQueueHeadPE32_75391C     legacyUint32 // PE32 gesture list head cleared by GAME.EXE 004FCADC.
	moverTypeIndex_81B128                legacyUint32 // GAME.EXE 0x511E60 caches the Mover object type.
	coopPickupCount_81B134               legacyInt32  // GAME.EXE 00513AD3 counts co-op pickups in the current frame.
	coopCarryLimitWarned_81B138          legacyUint32 // GAME.EXE 00513BF0 records that the carry warning was sent.
	mapgenGridTableToken_833A80          legacyUint32 // GAME.EXE 0x520ED0 stores the grid row-table pointer.
	mapgenGridHalfSize_833A84            legacyUint32 // GAME.EXE 0x520EBD stores the grid half-size.
	mapgenGridSideSize_833A88            legacyUint32 // GAME.EXE 0x520EAD stores the side length.
	mapgenScratchBufferToken_833A98      legacyUint32 // GAME.EXE 0x5213F4 stores the 0x2000-byte buffer pointer.
	mapgenRoomListHeadToken_833A9C       legacyUint32 // GAME.EXE 0x521752 stores the room list head.
	mapgenMaximumRoomDistanceBits_833AB0 legacyUint32 // GAME.EXE 0x525AFC stores the maximum room distance as float32.
	mapgenPrefabStartCount_833AF8        legacyUint32 // GAME.EXE 0x525E33 stores the start count after limiting it to five.
	equipmentWoodenShieldType_833F24     legacyUint32 // GAME.EXE 0053E826 caches the WoodenShield type.
	equipmentSteelShieldType_833F28      legacyUint32 // GAME.EXE 0053E833 caches the SteelShield type.
	scriptMergeFirstGlobalCount_8341E0   legacyUint32 // GAME.EXE 0x5421E0 stores the first script's global symbol count.
	scriptMergeFirstStringCount_8341E4   legacyUint32 // GAME.EXE 0x54196F stores the first script's string count.
	scriptMergeFirstFunctionCount_8341E8 legacyUint32 // GAME.EXE 0x541AF3 stores the first script's function count.
	collisionTriggerType_834620          legacyUint32 // GAME.EXE 0054837B caches the Trigger type for object collisions.
	collisionRecordHeadPE32_834A2C       legacyUint32 // GAME.EXE 005486BF stores the PE32 collision record list head.
	doorUpdatePending_834A34             legacyUint32 // Native queue marker for the PE32 door update list headed at 00548844.
	mapRuleSectionMode_83C808            legacyUint32 // GAME.EXE 0057A7A6 stores the mode for the current map rule section.

	lightGridOriginX_85B7C8             legacyUint32
	lightGridOriginY_85B7CC             legacyUint32
	wolPrivateTeamID_85DC54             legacyUint32 // GAME.EXE 0040C915 stores the private team ID from the WOL reply.
	wolLastEventResult_85DEC0           legacyUint32 // GAME.EXE 0x41DAB3 clears the WOL result on the fallback state change.
	floorBufferWorldX_973CB8            legacyUint32
	floorBufferWorldY_973CBC            legacyUint32
	floorBufferCellLeft_973CC0          legacyUint32
	floorBufferCellTop_973CC4           legacyUint32
	floorBufferWrapX_973CC8             legacyUint32
	floorBufferWrapY_973CCC             legacyUint32
	horizontalSpriteClipPending_973F30  legacyUint32
	viewportClipRight_975D20            legacyUint32
	viewportClipTop_975D34              legacyUint32
	viewportClipLeft_975D38             legacyUint32
	viewportClipBottom_975D44           legacyUint32
	mapgenPlacementOrdinal_97CB44       legacyUint32 // Prefab placement ordinal used in the group name at 00504781.
	mapgenSelectedVariant_97CB68        legacyUint32
	mapgenWallRebuildMode_97CB78        legacyUint32 // GAME.EXE 0x51D61B checks for wall rebuilding.
	wolReconnectScheduled_655510        legacyUint32 // GAME.EXE 0x41E43C marks the reconnect process as scheduled.
	wolReconnectLoginInProgress_655514  legacyUint32 // GAME.EXE 0x41E3F1 marks the login attempt after restoring the record.
	wolReconnectAttemptFrame_655518     legacyUint32 // GAME.EXE 0x41E463 stores the scheduled attempt frame.
	wolReconnectStartedFrame_65551C     legacyUint32 // GAME.EXE 0x41E45B saves the first frame for the time limit.
	wolListedChannelCount_655948        legacyUint32 // GAME.EXE 0x41EE34 increments the count after linking a channel entry.
	wolListedChannelPopulation_65594C   legacyUint32 // GAME.EXE 0x41EE41 sums the counts stored in the channel records.
	wolSelectedChannelGroup_655950      legacyUint32 // GAME.EXE 0x41EBE6 stores the selected channel group pointer.
	wolGameListTail_656258              legacyUint32 // GAME.EXE 0x41F5C1 updates the game list tail after appending a record.
	wolGameListCursor_65625C            legacyUint32 // GAME.EXE 0x41F733 advances the game list cursor.
	clientMapInfoOverlayEnabled_69A914  legacyUint32 // GAME.EXE 00436380 reads the console overlay state.
	lobbyServerInfoOpen_69B564          legacyUint32
	lobbyRefreshDeferred_69B594         legacyInt32
	legacyFontCount_69BAD0              legacyUint32
	clientRenderReady_69D774            legacyUint32
	wolLostConnectionNotice_69F0D4      legacyUint32 // GAME.EXE 0044A8F6 selects woldisc.c:LostConnection when the word is 1.
	briefingNarrationEnabled_69F48C     legacyUint32
	briefingSaveWindowOpened_69F4AC     legacyUint32 // GAME.EXE 0044E873 records that the briefing already opened the save window.
	questStartOverlayActive_750424      legacyUint32 // GAME.EXE 004D7082 sets the original DWORD at 0x750424.
	worldDrawSuppressed_85B7C4          legacyUint32 // GAME.EXE 0044E011 sets the flag after the screen darkens.
	serverConnectionType_5D53A0         legacyUint32
	nox_server_sanctuaryHelp_54276      legacyUint32
	nox_server_sendMotd_108752          legacyUint32
	lobbyServerResultCount_69B584       legacyUint32
	lightningMaxSubdivisions_5B2828     legacyUint32
	optionsRequestedDisplayDepth_5B1350 legacyUint32 // GAME.EXE 004AAC82 and 004AAC91 store the requested color depth.
	nextMapPolygonVertexIndex_595BC4    legacyUint32 // GAME.EXE 00420D34 advances the vertex allocation limit.
	summonCommandPopupWidth_5B4084      legacyUint32 // GAME.EXE 004C25D7 stores the padded width of the longest command label.
	doubleOneBits_583978                legacyUint64
	doubleHalfBits_583998               legacyUint64
	fixedPointScaleBits_5839A0          legacyUint64
	collisionFeedbackTicks_753258       legacyUint64 // GAME.EXE 004EC0B5 and 004EC0BA save both words of the shared collision feedback timestamp.
}{
	serverOptionRulesNeedInit_5A6A78:    0x1,
	inventoryTrayOffsetY_5A83F8:         0xffffff1f,
	colorSelectionUseDefaults_5B0D7C:    0x1,
	itemAmountAnchorOffsetX_5B3CA0:      0x67,
	itemAmountAnchorOffsetY_5B3CA4:      0x26,
	scriptObjectCacheNeedsInit_5C0DEC:   0x1,
	lobbyListMode_59C570:                0x1,
	lobbySelectedRegion_59C574:          -1,
	nox_server_sanctuaryHelp_54276:      0x1,
	nox_server_sendMotd_108752:          0x1,
	lightningMaxSubdivisions_5B2828:     0x8,
	optionsRequestedDisplayDepth_5B1350: 0x8,
	nextMapPolygonVertexIndex_595BC4:    0x1,
	summonCommandPopupWidth_5B4084:      0x32,
	doubleOneBits_583978:                0x3ff0000000000000,
	doubleHalfBits_583998:               0x3fe0000000000000,
	fixedPointScaleBits_5839A0:          0x40f0000000000000,
}
