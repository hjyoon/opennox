package opennox

import (
	"image/color"
	"os"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	ns4 "github.com/opennox/noxscript/ns/v4"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// resetMapScriptState_511E60 releases the old map script and activators and
// clears campaign pickup counters. GAME.EXE PE32 file offset 0x111E60.
func (s *Server) resetMapScriptState_511E60() {
	s.VMsShutdown()
	if legacy.GetMoverTypeIndex_81B128() == 0 {
		legacy.SetMoverTypeIndex_81B128(s.Types.IndByID("Mover"))
	}
	s.ClearScriptTriggers()
	s.noxScript.Reset()
	s.Activators.CancelAll()
	*memmap.PtrUint32(0x5D4594, legacy.CoopPickupFrameOffset_81B130) = 0
	legacy.SetCoopPickupCount_81B134(0)
	legacy.SetCoopCarryLimitWarned_81B138(0)
}

func (s *noxScript) Reset() {
	s.NoxScriptVM.Reset()
	legacy.SetScriptWideStringCount_75AE20(0)
}

var (
	nox_script_objTelekinesisHand int
	nox_script_objCinemaRemove    []int
	scriptSpellCaster_753914      *server.Object // GAME.EXE 00753914. 004FC9E2 stores the ImaginaryCaster used for spells cast from a position.
)

var _ noxscript.VM = (*noxScript)(nil)

type noxScript struct {
	s *Server
	*server.NoxScriptVM
	pickupTypes scriptPickupTypeIndices
}

func (s *noxScript) Init(srv *Server) {
	s.s = srv
	s.NoxScriptVM = &srv.Server.NoxScriptVM
	s.NoxScriptVM.CallBuiltinNative = s.callBuiltinNative
}

func (s *noxScript) PopObject() *server.Object {
	return s.ScriptToObject(int(s.PopI32()))
}

func (s *noxScript) runInitialMapScript_507290() {
	s.RunFirst(restoreSoloMap_4DB240())
}

// ScriptToObject resolves a PE32 script handle at GAME.EXE 00511B60
// (file offset 0x111B60). The special handles and all ID comparisons operate
// on the original 32-bit stack word.
func (s *noxScript) ScriptToObject(scriptHandle int) *server.Object {
	const (
		scriptCallerHandle_511B67  = -1
		scriptTriggerHandle_511B89 = -2
	)
	scriptID := int32(scriptHandle)
	switch scriptID {
	case scriptCallerHandle_511B67:
		if caller := s.Caller(); caller != nil && !caller.Flags().Has(object.FlagDestroyed) {
			return caller
		}
		return nil
	case scriptTriggerHandle_511B89:
		if trigger := s.Trigger(); trigger != nil && !trigger.Flags().Has(object.FlagDestroyed) {
			return trigger
		}
		return nil
	}
	if cachedObject := legacy.FindCachedScriptObject_511C50(int(scriptID)); cachedObject != nil {
		return cachedObject
	}
	for worldObject := s.s.Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
		if !worldObject.Flags().Has(object.FlagDestroyed) && worldObject.ScriptIDVal == scriptID {
			legacy.CacheScriptObject_511D70(worldObject)
			return worldObject
		}
		for item := worldObject.FirstItem(); item != nil; item = item.NextItem() {
			if !item.Flags().Has(object.FlagDestroyed) && item.ScriptIDVal == scriptID {
				legacy.CacheScriptObject_511D70(item)
				return item
			}
		}
	}
	for pendingObject := s.s.Objs.FirstPending(); pendingObject != nil; pendingObject = pendingObject.Next() {
		if !pendingObject.Flags().Has(object.FlagDestroyed) && pendingObject.ScriptIDVal == scriptID {
			legacy.CacheScriptObject_511D70(pendingObject)
			return pendingObject
		}
	}
	return nil
}

func noxScriptEndGame(campaignIndex int) {
	endingCampaignIndex_5D304C = campaignIndex
	campaignProgressFlags_83AB90 |= 1 << campaignIndex
	nox_xxx_cliPlayMapIntro_44E0B0(1)
	clearCoopPause_413960()
	setInGameHUDHidden_477530(false)
	requestClientQuit_4460C0()
}

func noxScriptStartupScreen(screenNumber int) {
	legacy.PrepareScriptStartupScreen_516600()
	fadeForScriptStartupScreen_5165D0(screenNumber)
}

func fadeForScriptStartupScreen_5165D0(screenNumber int) {
	*memmap.PtrUint32(0x5D4594, legacy.ChapterEndScreenIndexOffset_81B120) = uint32(screenNumber - 1)
	setCoopPaused_413A00(1)
	noxClient.r.FadeInScreen(25, true, func() {
		legacy.FinishChapter_516570()
	})
}

func (s *Server) CinemaPlayers(enable bool) {
	if nox_script_objTelekinesisHand == 0 {
		nox_script_objTelekinesisHand = s.Types.IndByID("TelekinesisHand")
	}
	const (
		perc       = 0.16
		fadeOutDur = 30
		fadeInDur  = 10
	)
	if !enable {
		if noxClient.r.FadeOutCinema(perc, fadeOutDur, color.Black) {
			setInGameHUDHidden_477530(false)
		}
		for it := s.Objs.First(); it != nil; it = it.Next() {
			if int(it.TypeInd) == nox_script_objTelekinesisHand {
				if f := it.Flags(); f.Has(object.FlagNoCollide) {
					it.ObjFlags = f &^ object.FlagNoCollide
				}
			}
		}
		return
	}
	inFade := noxClient.r.CheckFade(noxrender.FadeInCinemaKey)
	if noxClient.r.FadeInCinema(perc, fadeInDur, color.Black) {
		setInGameHUDHidden_477530(true)
	}
	if inFade {
		return
	}
	if len(nox_script_objCinemaRemove) == 0 {
		for _, name := range []string{
			"ToxicCloud", "SmallToxicCloud", "Meteor", "SmallFist", "MediumFist", "LargeFist", "Pixie",
		} {
			nox_script_objCinemaRemove = append(nox_script_objCinemaRemove, s.Types.IndByID(name))
		}
	}

	var next *server.Object
	for it := s.Objs.MissileList; it != nil; it = next {
		next = it.Next()
		if int(it.TypeInd) != int(memmap.Uint32(0x5D4594, 2386900)) {
			asObjectS(it).Delete()
		}
	}

	next = nil
	for it := s.Objs.First(); it != nil; it = next {
		next = it.Next()
		if it.Owner() != nil {
			for _, id := range nox_script_objCinemaRemove {
				if int(it.TypeInd) == id {
					asObjectS(it).Delete()
					break
				}
			}
		} else {
			if int(it.TypeInd) == nox_script_objTelekinesisHand {
				if f := it.Flags(); !f.Has(object.FlagNoCollide) {
					it.ObjFlags = f | object.FlagNoCollide
				}
			}
			s.Spells.Dur.CancelFor(spell.SPELL_WALL, it)
			s.Spells.Dur.CancelFor(spell.SPELL_MANA_BOMB, it)
			s.Spells.Dur.CancelFor(spell.SPELL_LIGHTNING, it)
			s.Spells.Dur.CancelFor(spell.SPELL_CHAIN_LIGHTNING, it)
			s.Spells.Dur.CancelFor(spell.SPELL_DRAIN_MANA, it)
			s.Spells.Dur.CancelFor(spell.SPELL_FORCE_OF_NATURE, it)
			s.Spells.Dur.CancelFor(spell.SPELL_GREATER_HEAL, it)
			s.Spells.Dur.CancelFor(spell.SPELL_CHANNEL_LIFE, it)
			s.Spells.Dur.CancelFor(spell.SPELL_CHARM, it)
			s.Spells.Dur.CancelFor(spell.SPELL_BLINK, it)
			s.Spells.Dur.CancelFor(spell.SPELL_SWAP, it)
			s.Spells.Dur.CancelFor(spell.SPELL_TURN_UNDEAD, it)
			s.Spells.Dur.CancelFor(spell.SPELL_PLASMA, it)
			s.Spells.Dur.CancelFor(spell.SPELL_SUMMON_BAT, it)
		}
	}
}

func mergeMapScriptFiles_541670(previousPath, currentPath, destinationPath *byte) int {
	if previousPath == nil {
		return 0
	}
	if currentPath == nil {
		return 0
	}
	if destinationPath == nil {
		return 0
	}
	previous, current, destination := alloc.GoString(previousPath), alloc.GoString(currentPath), alloc.GoString(destinationPath)
	previousFile, err := ifs.Open(previous)
	if err != nil {
		return 0
	}
	defer previousFile.Close()

	currentFile, err := ifs.Open(current)
	if err != nil {
		return 0
	}
	defer currentFile.Close()

	previousSize, _ := binfile.FileSize(previousFile)
	if previousSize == 0 {
		ifs.Remove(destination)
		ifs.Rename(current, destination)
		return 1
	}

	currentSize, _ := binfile.FileSize(currentFile)
	if currentSize == 0 {
		ifs.Remove(destination)
		ifs.Rename(previous, destination)
		return 1
	}

	// Original 00541762 passes "w+b": a later placement has moved the old
	// blend away, so the destination must be created and stale bytes removed.
	destinationFile, err := ifs.OpenFile(destination, os.O_RDWR|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return 0
	}
	defer destinationFile.Close()
	legacy.MergeMapScripts_5417C0(binfile.NewFile(previousFile), binfile.NewFile(currentFile), binfile.NewFile(destinationFile))
	return 1
}

func (s *noxScript) ActResolveObjs() {
	s.s.Activators.ResolveObjs(func(id int) *server.Object {
		return s.ScriptToObject(id)
	})
}

func (s *noxScript) NoxScript() ns4.Implementation {
	return s.s.NoxScript()
}

func (s *noxScript) PopWallGroupNS() ns4.WallGroupObj {
	g := s.PopGroup()
	if g == nil || s.s.MapGroups.MapGroupType(g) != server.MapGroupWalls {
		return nil
	}
	return nsWallGroup{s.s, g}
}

func (s *noxScript) PopObjectNS() ns4.Obj {
	obj := s.ScriptToObject(int(s.PopI32()))
	return s.s.noxScriptP().toObj(obj)
}

func (s *noxScript) PopObjGroupNS() ns4.ObjGroup {
	g := s.PopGroup()
	if g == nil || s.s.MapGroups.MapGroupType(g) != server.MapGroupObjects {
		return nil
	}
	return nsObjGroup{s.s, g}
}

const scriptCallbackResultOffset_75ABF8 = 1599076 // GAME.EXE 00502498 clears the shared return word.

func (s *noxScript) ScriptCallback(callback *server.ScriptCallback, caller, trigger *server.Object, eventCode server.ScriptEventType) unsafe.Pointer {
	s.dispatchScriptEventHooks(eventCode, caller, trigger)
	resultWord := memmap.PtrUint32(0x5D4594, scriptCallbackResultOffset_75ABF8)
	resultWord = s.RunScriptCallback_502490(callback, caller, trigger, resultWord)
	return unsafe.Pointer(resultWord)
}
