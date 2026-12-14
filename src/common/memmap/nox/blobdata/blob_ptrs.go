package blobdata

import (
	"unsafe"
)

type Ptrs struct {
	QuickbarDataSlot_5A7968        *unsafe.Pointer // GAME.EXE initially points to 006D4818.
	AudioRuntimeStateSlot_5ACE08   *unsafe.Pointer // GAME.EXE initially points to 006F7A88.
	EffectsVolumeTimersSlot_5A601C *unsafe.Pointer // GAME.EXE initially points to 006D38E0.
	MusicVolumeTimersSlot_59DBEC   *unsafe.Pointer // GAME.EXE initially points to 0069BA08.
	DialogVolumeTimersSlot_5A4FE4  *unsafe.Pointer // GAME.EXE initially points to 0069F398.
	MasterVolumeTimersSlot_59ACE8  *unsafe.Pointer // GAME.EXE initially points to 00699190.

	EngageBrilliance_4DFB50                   unsafe.Pointer // PE32 0x0DFB50 from 0x0058DAC0, 0x005B7DE0.
	Ptr_nox_xxx_effectSpeedEngage_4DFC30      unsafe.Pointer
	EngageFireProtection_4DFD10               unsafe.Pointer // PE32 0x0DFD10 from 0x0058DAE8, 0x005B7E08.
	Ptr_nox_xxx_buff_4DFD80                   unsafe.Pointer
	Ptr_nox_xxx_checkPoisonProtectEnch_4DFDE0 unsafe.Pointer
	EngageRegeneration_4E0140                 unsafe.Pointer // PE32 0x0E0140 from 0x0058DB24, 0x005B7E44.

	TransferQuickbarSaveSection_41C280   unsafe.Pointer // PE32 0x01C280 from 0x00594A88.
	Ptr_nox_xxx_parseFileInfoData_41C3B0 unsafe.Pointer
	TransferMusicSaveSection_41C780      unsafe.Pointer // PE32 0x01C780 from 0x00594AA0.

	AudioCreateVoice_43EC30                  unsafe.Pointer // PE32 0x03EC30 from 0x0059DF04.
	AudioDestroyVoice_43ECB0                 unsafe.Pointer // PE32 0x03ECB0 from 0x0059DF08.
	AudioPlayVoice_43ED00                    unsafe.Pointer // PE32 0x03ED00 from 0x0059DF0C.
	AudioStopVoice_43EFD0                    unsafe.Pointer // PE32 0x03EFD0 from 0x0059DF10.
	AudioPauseVoice_43F010                   unsafe.Pointer // PE32 0x03F010 from 0x0059DF14.
	AudioResumeVoice_43F030                  unsafe.Pointer // PE32 0x03F030 from 0x0059DF18.
	AudioVoiceStatus_43F050                  unsafe.Pointer // PE32 0x03F050 from 0x0059DF1C.
	AudioRefreshVoice_43F060                 unsafe.Pointer // PE32 0x03F060 from 0x0059DF20.
	AudioRestartVoice_43F0D0                 unsafe.Pointer // PE32 0x03F0D0 from 0x0059DF24.
	AudioCreateDevice_43E940                 unsafe.Pointer // PE32 0x03E940 from 0x0059DF3C.
	AudioDestroyDevice_43E9F0                unsafe.Pointer // PE32 0x03E9F0 from 0x0059DF40.
	AudioCreateContext_43EA20                unsafe.Pointer // PE32 0x03EA20 from 0x0059DF44.
	AudioDestroyContext_43EC10               unsafe.Pointer // PE32 0x03EC10 from 0x0059DF48.
	ParseGameConfigMap_4A7A80                unsafe.Pointer // PE32 0x0A7A80 from 0x005B0F98.
	ParseGameConfigWOLLogin_4A7AC0           unsafe.Pointer // PE32 0x0A7AC0 from 0x005B0FAC.
	ParseGameConfigWOLPassword_4A7B00        unsafe.Pointer // PE32 0x0A7B00 from 0x005B0FC0.
	ParseGameConfigMode_4A7B40               unsafe.Pointer // PE32 0x0A7B40 from 0x005B0FD4.
	ParseGameConfigTeamCount_4A7BA0          unsafe.Pointer // PE32 0x0A7BA0 from 0x005B0FE8.
	ParseGameConfigTeam1Name_4A7BC0          unsafe.Pointer // PE32 0x0A7BC0 from 0x005B0FFC.
	ParseGameConfigTeam2Name_4A7C00          unsafe.Pointer // PE32 0x0A7C00 from 0x005B1010.
	ParseGameConfigLadder_4A7C40             unsafe.Pointer // PE32 0x0A7C40 from 0x005B1024.
	ParseGameConfigStartCoordinates_4A7C60   unsafe.Pointer // PE32 0x0A7C60 from 0x005B1038.
	ParseGameConfigServerIndex_4A7CE0        unsafe.Pointer // PE32 0x0A7CE0 from 0x005B104C.
	ParseGameConfigChatServer_4A7D00         unsafe.Pointer // PE32 0x0A7D00 from 0x005B1060.
	ParseGameConfigQuadrant_4A7D50           unsafe.Pointer // PE32 0x0A7D50 from 0x005B1074.
	Ptr_nox_xxx_updDrawColorlight_4CE390     unsafe.Pointer
	Ptr_nox_xxx_updDrawCloud_4CE1D0          unsafe.Pointer
	UpdateSmallCloudDrawable_4CE360          unsafe.Pointer // PE32 0x0CE360 from 0x005B1BF4.
	Ptr_nox_xxx_updDrawDBall_4CDF80          unsafe.Pointer
	UpdateDeathBallFragmentDrawable_4CE0A0   unsafe.Pointer // PE32 0x0CE0A0 from 0x005B1C04.
	Ptr_nox_xxx_updDrawDBallCharge_4CE0C0    unsafe.Pointer
	Ptr_nox_xxx_updDrawMagic_4CDD80          unsafe.Pointer
	Ptr_nox_xxx_updDrawSparkleTrail_4CDBF0   unsafe.Pointer
	Ptr_nox_xxx_updDrawMagicMissile_4CD9E0   unsafe.Pointer
	Ptr_nox_xxx_updDrawTeleportWake_4CD8D0   unsafe.Pointer
	UpdateDrainManaDrawable_4CD690           unsafe.Pointer // PE32 0x0CD690 from 0x005B1C34.
	UpdateHealDrawable_4CD450                unsafe.Pointer // PE32 0x0CD450 from 0x005B1C3C.
	UpdateCharmDrawable_4CD400               unsafe.Pointer // PE32 0x0CD400 from 0x005B1C44.
	UpdateTitanFireballDrawable_4CCE70       unsafe.Pointer // PE32 0x0CCE70 from 0x005B1C4C.
	UpdateStrongFireballDrawable_4CD090      unsafe.Pointer // PE32 0x0CD090 from 0x005B1C54.
	UpdateFireballDrawable_4CD0C0            unsafe.Pointer // PE32 0x0CD0C0 from 0x005B1C5C.
	UpdateWeakFireballDrawable_4CD0F0        unsafe.Pointer // PE32 0x0CD0F0 from 0x005B1C64.
	UpdatePitifulFireballDrawable_4CD120     unsafe.Pointer // PE32 0x0CD120 from 0x005B1C6C.
	Ptr_nox_xxx_updDrawFist_4CCDB0           unsafe.Pointer
	UpdateMeteorDrawable_4CCD00              unsafe.Pointer // PE32 0x0CCD00 from 0x005B1C7C.
	Ptr_nox_xxx_updDrawUndeadKiller_4CCCF0   unsafe.Pointer
	Ptr_nox_xxx_updDrawManabombCharge_4CCAC0 unsafe.Pointer
	Ptr_nox_xxx_updDrawVortexSource_4CC950   unsafe.Pointer
	UpdateLinearOrbDrawable_4CA650           unsafe.Pointer // PE32 0x0CA650 from 0x005B1C9C.
	Ptr_nox_xxx_updDrawMonsterGen_4BC920     unsafe.Pointer
	RefreshServerSpellFilter_454120          unsafe.Pointer // PE32 0x054120 from 0x005B2F34.
	RefreshServerObjectFilter_453750         unsafe.Pointer // PE32 0x053750 from 0x005B2F38, 0x005B2F3C.

	Ptr_nox_xxx_strikeOgre_549220           unsafe.Pointer
	Ptr_nox_xxx_strikeScorpion_5495B0       unsafe.Pointer
	Ptr_nox_xxx_strikeVileZombie_549700     unsafe.Pointer
	Ptr_nox_xxx_strikeStoneGolem_5497E0     unsafe.Pointer
	Ptr_nox_xxx_strikeMechGolem_549960      unsafe.Pointer
	Ptr_nox_xxx_strikeWasp_549980           unsafe.Pointer
	Ptr_nox_xxx_strikeSpider_549BC0         unsafe.Pointer
	Ptr_nox_xxx_strikeSpittingSpider_549CA0 unsafe.Pointer
	Ptr_nox_xxx_strikeGhost_549A60          unsafe.Pointer
	Ptr_nox_xxx_strikeBomber_549BB0         unsafe.Pointer
	Ptr_nox_xxx_strikeMonsterDefault_549380 unsafe.Pointer
	MonsterDeadEmberDemon_549D80            unsafe.Pointer // PE32 0x149D80 from 0x005CD1DC.
	MonsterDeadDemon_549E00                 unsafe.Pointer // PE32 0x149E00 from 0x005CD1E4.
	MonsterDeadImp_549E70                   unsafe.Pointer // PE32 0x149E70 from 0x005CD1EC.
	MonsterDeadMechGolem_549E90             unsafe.Pointer // PE32 0x149E90 from 0x005CD1F4.
	MonsterDeadGolem_549FA0                 unsafe.Pointer // PE32 0x149FA0 from 0x005CD1FC.
	Ptr_nox_bomberDead_54A150               unsafe.Pointer
	MonsterDeadSpider_54A250                unsafe.Pointer // PE32 0x14A250 from 0x005CD20C.
	MonsterDeadSkeleton_54A310              unsafe.Pointer // PE32 0x14A310 from 0x005CD214.
	MonsterDeadSkeletonLord_54A750          unsafe.Pointer // PE32 0x14A750 from 0x005CD21C.
	Ptr_nox_xxx_monsterDeadTroll_54A270     unsafe.Pointer
	MonsterDieArcher_54A890                 unsafe.Pointer // PE32 0x14A890 from 0x005CD234.
	MonsterDieOgre_54A900                   unsafe.Pointer // PE32 0x14A900 from 0x005CD23C.
	MonsterDieSwordsman_54A7D0              unsafe.Pointer // PE32 0x14A7D0 from 0x005CD244.
	MonsterDieUrchinShaman_54A850           unsafe.Pointer // PE32 0x14A850 from 0x005CD24C.
	MonsterDieOgreWarlord_54A950            unsafe.Pointer // PE32 0x14A950 from 0x005CD254.
}
