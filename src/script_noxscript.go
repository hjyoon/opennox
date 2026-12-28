package opennox

import (
	"unsafe"

	"github.com/opennox/libs/object"
	ns4 "github.com/opennox/noxscript/ns/v4"

	"github.com/opennox/opennox/v1/common/memmap"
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
	s.NoxScriptVM.ResetCompiledScript_5058F0()
	legacy.SetScriptWideStringCount_75AE20(0)
}

var (
	scriptSpellCaster_753914 *server.Object // GAME.EXE 00753914. 004FC9E2 stores the ImaginaryCaster used for spells cast from a position.
)

var _ noxscript.VM = (*noxScript)(nil)

type noxScript struct {
	s *Server
	*server.NoxScriptVM
	pickupTypes        scriptPickupTypeIndices
	objectCache_81B058 legacy.ScriptObjectCache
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
	s.RunFirst(legacy.SoloMapRestoreInWorld(s.s.Server).Pending_751F44 != 0)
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
	cache := &s.objectCache_81B058
	if cachedObject := cache.Find_511C50(scriptID); cachedObject != nil {
		return cachedObject
	}
	for worldObject := s.s.Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
		if !worldObject.Flags().Has(object.FlagDestroyed) && worldObject.ScriptIDVal == scriptID {
			cache.Remember_511D70(worldObject)
			return worldObject
		}
		for item := worldObject.FirstItem(); item != nil; item = item.NextItem() {
			if !item.Flags().Has(object.FlagDestroyed) && item.ScriptIDVal == scriptID {
				cache.Remember_511D70(item)
				return item
			}
		}
	}
	for pendingObject := s.s.Objs.FirstPending(); pendingObject != nil; pendingObject = pendingObject.Next() {
		if !pendingObject.Flags().Has(object.FlagDestroyed) && pendingObject.ScriptIDVal == scriptID {
			cache.Remember_511D70(pendingObject)
			return pendingObject
		}
	}
	return nil
}

// endClassicCampaign_516E10 forwards the original campaign DWORD.
// GAME.EXE PE32 file offset 0x116E10.
func endClassicCampaign_516E10(vm noxscript.VM) int {
	endCampaign_578C90(vm.PopI32())
	return 0
}

// endCampaign_578C90 stores the complete index and applies the x86 byte
// shift with a five-bit count before starting the final screen.
// GAME.EXE PE32 file offset 0x178C90.
func endCampaign_578C90(campaignIndex int32) {
	endingCampaignIndex_5D304C = int(campaignIndex)
	campaignProgressFlags_83AB90 |= byte(1) << (uint32(campaignIndex) & 31)
	noxClient.showBlackScreen_44E0B0(true)
	clearCoopPause_413960()
	setInGameHUDHidden_477530(false)
	requestClientQuit_4460C0()
}

// startClassicChapterScreen_516600 prepares the host's journal and keys
// before the screen selector is popped. GAME.EXE PE32 file offset 0x116600.
func startClassicChapterScreen_516600(vm noxscript.VM) int {
	legacy.PrepareScriptStartupScreen_516600()
	queueScriptChapterFade_5165D0(vm.PopU32())
	return 0
}

// startClassicDeathScreen_516680 clears the transition word first.
// GAME.EXE PE32 file offset 0x116680.
func startClassicDeathScreen_516680(vm noxscript.VM) int {
	*memmap.PtrUint32(0x5D4594, legacy.ChapterEndTransitionFlagOffset_81B124) = 0
	queueScriptChapterFade_5165D0(vm.PopU32())
	return 0
}

// queueScriptChapterFade_5165D0 decrements the one-based selector as a
// DWORD and starts a 25-frame menu fade. PE32 file offset 0x1165D0.
func queueScriptChapterFade_5165D0(screenNumber uint32) {
	*memmap.PtrUint32(0x5D4594, legacy.ChapterEndScreenIndexOffset_81B120) = screenNumber - 1
	setCoopPaused_413A00(1)
	noxClient.r.FadeInScreen(25, true, legacy.FinishChapter_516570)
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
	return legacy.MergeMapScriptPaths_541670(alloc.GoString(previousPath), alloc.GoString(currentPath), alloc.GoString(destinationPath))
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
