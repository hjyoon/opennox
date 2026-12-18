package opennox

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/env"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/types"
	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const pendingCharacterSaveTransfersOffset_6552F8 = 527716 // GAME.EXE 0x419EC2 sets the player bit.
const (
	coopSaveHeaderBit8Offset_751F58 = 1563076 // GAME.EXE 0x4DB47A reads the word that supplies save header bit 8.
)

var (
	questShutdownAfterSaveTransfers_751F38 = false // GAME.EXE 0x4DCD56 starts waiting for saves before shutdown.
	coopExitMigrationPending_751F4C        = false // GAME.EXE 0x4DCBF4 stores the cooperative exit migration flag.
	questHostWasClosedBeforeSaving_751F3C  = false // GAME.EXE 0x4DCD4C records the host's closed state.
	questQuitSaveRequested_69DF30          = false // GAME.EXE 0x4460A4 records the client's quit save request.
	shutdownRequested_69DF38               = false // GAME.EXE 0x446145 requests shutdown.
	serverQuitPendingAcks_69DF2C           = 0     // GAME.EXE 0x446076 records each acknowledgement.
	quitStartFrame_69DF3C                  uint32  // GAME.EXE 0x44623F starts the quit wait at the current frame.
)

var coopSave struct {
	slotName     string         // GAME.EXE VA 0x750B20, written at PE32 file offset 0x0DB145.
	requested    bool           // GAME.EXE VA 0x751F5C, written at PE32 file offset 0x0DB19B.
	exit         *server.Object // GAME.EXE VA 0x751F60, written at PE32 file offset 0x0DB18E.
	requestFrame uint32         // GAME.EXE VA 0x751F64, written at PE32 file offset 0x0DB185.
	delayFrames  uint32         // GAME.EXE VA 0x751F68, written at PE32 file offset 0x0DB179.
}

var soloMapRestore struct {
	pending     bool   // GAME.EXE VA 0x751F44, written at PE32 file offset 0x0DB224.
	useSavedMap bool   // GAME.EXE VA 0x751F48, written at PE32 file offset 0x0DB234.
	path        string // GAME.EXE VA 0x75132C, written at PE32 file offset 0x0DB285.
}

func clientLoadCoopGame(name string) bool {
	legacy.SetCoopLoadPending_4DCC70(1)
	noxflags.SetGame(noxflags.GameMapIOInProgress)
	serviceAudioDuringBlockingWork_43F140(500)
	res := loadCoopGame_4DB7E0(name)
	serviceDigitalAudio_43F1A0()
	noxflags.UnsetGame(noxflags.GameMapIOInProgress)
	*memmap.PtrUint32(0x5D4594, legacy.LastCoopLoadFrameOffset_751F50) = noxServer.Frame()
	return res
}

func makeSaveDir(name string) (string, error) {
	dir := datapath.Save(name)
	err := ifs.Mkdir(dir)
	return dir, err
}

// GAME.EXE 004DBE10 (PE32 0x0DBE10) removes Player.plr first, then the
// direct files in each map directory before trying to remove the slot.
func deleteCoopSaveSlot_4DBE10(name string, removeSlot bool) error {
	saveDir := ifs.Normalize(datapath.Save())
	slotPath := ifs.Normalize(datapath.Save(name))
	if filepath.Dir(slotPath) != saveDir {
		return nil
	}
	saves, err := os.OpenRoot(saveDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer saves.Close()

	slotName := filepath.Base(slotPath)
	info, err := saves.Lstat(slotName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		// Preserve unlinking a slot symlink without visiting its target.
		if removeSlot && info.Mode()&os.ModeSymlink != 0 {
			return saves.Remove(slotName)
		}
		return nil
	}
	slot, err := saves.OpenRoot(slotName)
	if err != nil {
		return err
	}
	playerFile := filepath.Base(ifs.Normalize(filepath.Join(slotPath, common.PlayerFile)))
	if player, err := slot.Lstat(playerFile); err == nil && !player.IsDir() {
		_ = slot.Remove(playerFile)
	}
	directories, _ := fs.ReadDir(slot.FS(), ".")
	for _, directory := range directories {
		if !directory.IsDir() {
			continue
		}
		mapName := directory.Name()
		files, _ := fs.ReadDir(slot.FS(), mapName)
		for _, file := range files {
			if !file.IsDir() {
				_ = slot.Remove(filepath.Join(mapName, file.Name()))
			}
		}
		_ = slot.Remove(mapName)
	}
	_ = slot.Close()
	if removeSlot {
		return saves.Remove(slotName)
	}
	return nil
}

// copySaveSlot_4DC100 replaces a save slot once its player and map files have been copied.
// GAME.EXE VA 0x4DC100, PE32 file offset 0x0DC100.
func copySaveSlot_4DC100(from, to string) error {
	saveRoot := datapath.Save()
	fromPath, toPath := datapath.Save(from), datapath.Save(to)
	if filepath.Dir(fromPath) != saveRoot || filepath.Dir(toPath) != saveRoot {
		return fmt.Errorf("invalid save slot %q or %q: %w", from, to, os.ErrInvalid)
	}
	fromDir, toDir := ifs.Normalize(fromPath), ifs.Normalize(toPath)
	staging, err := os.MkdirTemp(ifs.Normalize(saveRoot), ".opennox-save-")
	if err != nil {
		return err
	}
	keepBackup := false
	defer func() {
		if !keepBackup {
			if err := os.RemoveAll(staging); err != nil {
				saveLog.Printf("remove save staging directory %q: %v", staging, err)
			}
		}
	}()

	prepared := filepath.Join(staging, "new")
	if err := os.Mkdir(prepared, 0777); err != nil {
		return err
	}
	if err := ifs.CopyDir(fromDir, prepared); err != nil {
		return err
	}

	previous := filepath.Join(staging, "previous")
	moveErr := os.Rename(toDir, previous)
	if moveErr != nil && !errors.Is(moveErr, os.ErrNotExist) {
		return moveErr
	}
	if err := os.Rename(prepared, toDir); err != nil {
		if moveErr == nil {
			if restoreErr := os.Rename(previous, toDir); restoreErr != nil {
				keepBackup = true
				return errors.Join(err, fmt.Errorf("restore save slot from %q: %w", previous, restoreErr))
			}
		}
		return err
	}
	return nil
}

func nox_client_checkSaveMapExistsTmp(name string) (string, error) {
	name = strings.ToLower(name)
	if i := strings.IndexByte(name, ':'); i > 0 {
		name = name[:i]
	}
	dir := strings.TrimSuffix(name, ".map")
	fname := datapath.Save(common.SaveTmp, dir, name)
	if _, err := ifs.Stat(fname); err != nil {
		return "", err
	}
	return fname, nil
}

func nox_client_countPlayerFiles04_4DC7D0() int {
	cnt, err := nox_client_countPlayerFiles(0x4)
	if err != nil {
		gameLog.Println("count player files:", err)
		return 0
	}
	return cnt
}

func nox_client_countPlayerFiles(flag byte) (int, error) {
	dir := datapath.Save()
	list, err := ifs.ReadDir(dir)
	if os.IsNotExist(err) {
		return 0, nil
	} else if err != nil {
		return 0, err
	}
	cnt := 0
	for _, fi := range list {
		if fi.IsDir() {
			continue
		}
		if strings.ToLower(filepath.Ext(fi.Name())) != ".plr" {
			continue
		}
		fname := filepath.Join(dir, fi.Name())
		if readPlayerSaveFlagByte_41A000(fname)&flag != 0 {
			cnt++
		}
	}
	return cnt, nil
}

func readPlayerSaveFlagByte_41A000(path string) byte {
	var preview server.SaveGameInfo
	legacy.ReadPlayerSavePreview_41A000(ifs.Denormalize(path), &preview)
	return byte(preview.Flags)
}

// GAME.EXE 0041C8F0 (PE32 0x01C8F0) writes the server's sections before
// appending client state at 0041CA4E.
func saveReceivedCharacter_41C8F0(path string, serverSections []byte) int {
	// Original 0041C90C uses 700 bytes. Keep the #304 fix for shorter
	// character transfers that a joined player's manual save can receive.
	const minimumRemoteSaveBytes = 216
	if !noxflags.HasGame(noxflags.GameHost) && len(serverSections) < minimumRemoteSaveBytes {
		str := strMan.GetStringInFile("Wol.c:WolApierror", "XferPlyr.c")
		noxConsole.Print(console.ColorBlue, str)
		printCenteredMessage_445490(str)
		saveLog.Printf("SavePlayerOnClient: Error - character file too small %q (%d vs %d)\n", path, len(serverSections), minimumRemoteSaveBytes)
		return 0
	}
	if !writeReceivedCharacterBody_41C996(path, serverSections) {
		return 0
	}

	save := clientCurSave()
	if noxflags.HasGame(noxflags.GameModeQuest) {
		save.Stage = byte(legacy.InventoryQuestLevel_6D4A88())
	} else {
		save.Stage = 0
	}
	if !savePlayerClientData_41A230(path) {
		networkLogPrint("SavePlayerOnClient: Unable to save client data to file\n")
		return 0
	}
	const savedNoticeID = "XferPlyr.c:CharacterSaved"
	notice := strMan.GetString(savedNoticeID)
	noxConsole.Print(console.ColorBlue, notice)
	if notice != "" {
		legacy.PrintCenteredMessage_445490(notice, savedNoticeID)
	}
	return 1
}

// GAME.EXE 0041C996 (PE32 0x01C996) opens and keys the file. OpenNox
// writes the full received body so the legacy low WORD at 0041C9FB
// cannot truncate a transfer before appending the client sections.
func writeReceivedCharacterBody_41C996(path string, serverSections []byte) bool {
	ifs.MkdirAll(datapath.Save())
	f, err := binfile.BinfileOpen(path, binfile.WriteOnly)
	if err != nil {
		saveLog.Printf("SavePlayerOnClient: Unable to open file %q\n", path)
		return false
	}
	defer f.Close()
	if err := f.SetKey(crypt.SaveKey); err != nil {
		saveLog.Printf("SavePlayerOnClient: Unable to key file %q: %v\n", path, err)
		return false
	}
	if len(serverSections) != 0 {
		f.Write(serverSections)
	}
	return true
}

func resetCoopSaveState_4DB100() {
	coopSave.requested = false
	coopSave.exit = nil
	legacy.SetMapRestoreMigrationCleanup_751F6C(0)
	coopExitMigrationPending_751F4C = false
	coopSave.delayFrames = 0
	coopSave.requestFrame = 0
	*memmap.PtrUint32(0x5D4594, legacy.CoopLoadPendingOffset_751F54) = 0
	*memmap.PtrUint32(0x5D4594, legacy.LastCoopLoadFrameOffset_751F50) = 0
}

// setCoopSaveRequest_4DB170 records the delay, current frame and exit before
// publishing the request. GAME.EXE PE32 file offset 0x0DB170.
func setCoopSaveRequest_4DB170(requested bool, exit *server.Object, delayFrames int) {
	coopSave.delayFrames = uint32(delayFrames)
	coopSave.requestFrame = noxServer.Frame()
	coopSave.exit = exit
	coopSave.requested = requested
	legacy.SetMapRestoreMigrationCleanup_751F6C(bool2int(exit != nil))
	if !requested {
		setCoopSaveHeaderBit8_4DCBD0(0)
	}
}

func setCoopSaveHeaderBit8_4DCBD0(value int) {
	*memmap.PtrUint32(0x5D4594, coopSaveHeaderBit8Offset_751F58) = uint32(value)
}

func coopSaveRequested_4DB1B0() bool {
	return coopSave.requested
}

func coopSaveBusy_4DCC90() int {
	return bool2int(coopSave.requested || coopSave.delayFrames != 0)
}

func coopSaveExit_4DB1C0() *server.Object {
	return coopSave.exit
}

func setCoopExitMigrationPending_4DCBF0(pending int) {
	coopExitMigrationPending_751F4C = pending != 0
}

func clearQuitStartFrame_446060() {
	quitStartFrame_69DF3C = 0
}

func quitWaitActive_446030() bool {
	return quitStartFrame_69DF3C != 0
}

func serverQuitAcksReceived_446090() bool {
	return serverQuitPendingAcks_69DF2C == 0
}

func questQuitSaveRequested_4460B0() bool {
	return questQuitSaveRequested_69DF30
}

func setQuestQuitSaveRequested_4460A0(requested int) {
	questQuitSaveRequested_69DF30 = requested != 0
}

func acknowledgeServerQuit_446070() {
	serverQuitPendingAcks_69DF2C--
	if serverQuitPendingAcks_69DF2C == 0 {
		finishShutdown_446380()
	}
}

func netXferSendAborted(act netxfer.Action) {
	switch act {
	case server.NetXferSavedata:
		if quitWaitActive_446030() {
			acknowledgeServerQuit_446070()
			if serverQuitAcksReceived_446090() {
				nox_game_exit_xxx2()
				clearQuitStartFrame_446060()
			}
		}
	case server.NetXferSaveServer:
		nox_game_exit_xxx2()
	}
}

func netXferSendDone(act netxfer.Action) {
	if act == server.NetXferSavedata && quitWaitActive_446030() {
		acknowledgeServerQuit_446070()
		if serverQuitAcksReceived_446090() {
			nox_game_exit_xxx2()
			clearQuitStartFrame_446060()
		}
	}
}

func netXferLocal(data netxfer.Data) {
	handleReceivedTransfer_40AF90(server.HostPlayerIndex, data)
	netXferSendDone(data.Action)
}

func shutdownRequested_446180() int {
	return bool2int(shutdownRequested_69DF38)
}

func isShutdownRequested() bool {
	return shutdownRequested_69DF38
}

func requestShutdown_446140() {
	shutdownRequested_69DF38 = true
	if noxflags.HasGame(noxflags.GameModeQuest) {
		if noxflags.HasGame(noxflags.GameHost) {
			noxServer.restoreSavedPlayerStats_4D6B10(false)
		}
	}
}

func finishQuestShutdownSaves_4DCE30() {
	if !questHostWasClosedBeforeSaving_751F3C {
		serverSetOpen()
	}
	requestShutdown_446140()
}

func hasPendingCharacterSaveTransfers_419F00() bool {
	return *memmap.PtrUint32(0x5D4594, pendingCharacterSaveTransfersOffset_6552F8) != 0
}

func setCharacterSaveTransferPending_419EB0(playerIndex ntype.PlayerInd, pending int) {
	if pending == 1 {
		*memmap.PtrUint32(0x5D4594, pendingCharacterSaveTransfersOffset_6552F8) |= 1 << playerIndex
	} else {
		*memmap.PtrUint32(0x5D4594, pendingCharacterSaveTransfersOffset_6552F8) &^= 1 << playerIndex
	}
}

func characterSaveTransferPending_419EE0(playerIndex ntype.PlayerInd) bool {
	return (*memmap.PtrUint32(0x5D4594, pendingCharacterSaveTransfersOffset_6552F8) & (1 << playerIndex)) != 0
}

func canSaveOrUseCoopExit_4DCC10(unit *server.Object) int {
	allowed := true
	if coopSave.delayFrames != 0 && coopSave.delayFrames+coopSave.requestFrame > unit.Server().Frame() {
		allowed = false
	}
	if (*server.PlayerUpdateData)(unit.UpdateData).DialogWith != nil {
		allowed = false
	}
	if unit.Flags().Has(object.FlagNoUpdate) {
		allowed = false
	}
	if unit.Flags().Has(object.FlagDead) {
		allowed = false
	}
	if legacy.BookRewardActive_45D9B0() == 1 {
		return 0
	}
	return bool2int(allowed)
}

func pollQuestShutdownSaves_4DCE00() {
	if questShutdownAfterSaveTransfers_751F38 {
		if !hasPendingCharacterSaveTransfers_419F00() {
			finishQuestShutdownSaves_4DCE30()
			questShutdownAfterSaveTransfers_751F38 = false
		}
	}
}

func xferDataCallback(conn server.XferConn, data netxfer.Data) {
	handleReceivedTransfer_40AF90(conn.Conn.Player(), data)
}

// handleReceivedTransfer_40AF90 dispatches completed transfers at GAME.EXE
// 0040AF90 (PE32 0x00AF90). OpenNox also accepts its own extended transfers.
func handleReceivedTransfer_40AF90(playerIndex ntype.PlayerInd, data netxfer.Data) {
	s := noxServer
	if s.NetXferHandle(playerIndex, data) {
		return
	}
	switch data.Action {
	case server.NetXferMOTD:
		legacy.StoreIncomingTransferBuffer_446520(legacy.ClientMOTDTransferSlot, data.Data)
	case server.NetXferSavedata:
		receiveCharacterSaveOnClient_40AFD3(data.Data)
	case server.NetXferSaveServer:
		s.receiveCharacterSaveOnServer_40B052(playerIndex, data.Data)
	}
}

// GAME.EXE 0040AFE8 (PE32 0x00AFE8) starts the save completion handshake
// after the write attempt, including when the local write failed.
func receiveCharacterSaveOnClient_40AFD3(data []byte) {
	saveReceivedCharacter_41C8F0(clientCurSave().Path(), data)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		if questQuitSaveRequested_4460B0() {
			requestShutdown_446140()
		} else {
			sendQuestSaveAcknowledgement_41D170()
		}
	} else if quitWaitActive_446030() && serverQuitAcksReceived_446090() {
		nox_game_exit_xxx2()
		clearQuitStartFrame_446060()
	}
}

// GAME.EXE 0040B052–0040B146 (PE32 0x00B052–0x00B146) stages the
// save. A selected Quest host keeps the file until the ready check at 004DCF20.
func (s *Server) receiveCharacterSaveOnServer_40B052(playerIndex ntype.PlayerInd, data []byte) {
	if playerIndex == server.HostPlayerIndex && s.questModeSelected_4D6F50() {
		stageReceivedQuestHostSave(data)
		return
	}
	path := datapath.Save("_temp_.dat")
	if !writeReceivedPlayerSave_41CD70(path, data) {
		if noxflags.HasGame(noxflags.GameModeQuest) && playerIndex != server.HostPlayerIndex {
			s.PlayerDisconnectByInd(playerIndex, server.PlayerDisconnectKicked)
		}
		return
	}
	loaded := legacy.LoadServerPlayerSave_41A2E0(path, playerIndex)
	// The original reads the live Quest flag after the restore call.
	if noxflags.HasGame(noxflags.GameModeQuest) {
		if loaded == 0 {
			s.PlayerDisconnectByInd(playerIndex, server.PlayerDisconnectKicked)
		} else if player := s.Players.ByInd(playerIndex); player != nil && player.PlayerUnit != nil {
			// GAME.EXE 0040B12A writes the DWORD at PE32 update offset 0x228.
			player.PlayerUnit.UpdateDataPlayer().QuestSavePending = 0
		}
	}
	ifs.Remove(path)
}

func stageReceivedQuestHostSave(data []byte) {
	// Other transfers can reuse _temp_.dat before the host is ready.
	f, err := os.CreateTemp(ifs.Normalize(datapath.Save()), ".quest-host-*.dat")
	if err != nil {
		saveLog.Printf("cannot reserve pending Quest host save: %v", err)
		return
	}
	path := f.Name()
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		saveLog.Printf("cannot close reserved Quest host save %q: %v", path, err)
		return
	}
	if !writeReceivedPlayerSave_41CD70(path, data) {
		_ = os.Remove(path)
		return
	}
	setPendingQuestHostSavePath_4DCEE0(path)
}

func writeReceivedPlayerSave_41CD70(path string, data []byte) (written bool) {
	f, err := binfile.BinfileOpen(path, binfile.WriteOnly)
	if err != nil {
		saveLog.Printf("SavePlayerDataFromClient: Can't open file %q: %v\n", path, err)
		return false
	}
	defer func() {
		if err := f.Close(); err != nil {
			saveLog.Printf("SavePlayerDataFromClient: Can't close file %q: %v", path, err)
			written = false
		}
		if !written {
			_ = ifs.Remove(path)
		}
	}()
	if err := f.SetKey(crypt.SaveKey); err != nil {
		saveLog.Printf("SavePlayerDataFromClient: Can't key file %q: %v\n", path, err)
		return false
	}
	if len(data) != 0 {
		if _, err := f.Write(data); err != nil {
			saveLog.Printf("SavePlayerDataFromClient: Can't write file %q: %v", path, err)
			return false
		}
	}
	return true
}

func (s *Server) deleteMapUnitsAndCoopPixies_4DB9C0() {
	var next *server.Object
	for unit := s.Objs.First(); unit != nil; unit = next {
		next = unit.Next()
		if legacy.IsOfflineMigratingMonster_4E5B50(unit) {
			asObjectS(unit).Delete()
		}
	}
	next = nil
	for missile := s.Objs.MissileList; missile != nil; missile = next {
		next = missile.Next()
		if legacy.IsCoopPlayerPixie_4E5B80(missile) != 0 {
			asObjectS(missile).Delete()
		}
	}
}

func closeBookForCoopLoad_4738D0() int {
	legacy.Nox_xxx_bookHideMB_45ACA0(1)
	return 1
}

// loadCoopGame_4DB7E0 restores a saved campaign map and its player.
// GAME.EXE PE32 file offset 0x0DB7E0.
func loadCoopGame_4DB7E0(slotName string) bool {
	if slotName == "" {
		return false
	}
	if noxflags.HasGame(noxflags.GameClient) && closeBookForCoopLoad_4738D0() == 0 {
		return false
	}
	s := noxServer
	s.deleteMapUnitsAndCoopPixies_4DB9C0()
	if slotName != common.SaveTmp && copySaveSlot_4DC100(slotName, common.SaveTmp) != nil {
		return false
	}
	playerSavePath := datapath.Save(common.SaveTmp, common.PlayerFile)
	if _, err := ifs.Stat(playerSavePath); os.IsNotExist(err) {
		legacy.PrintLocalizedToPlayers("SaveGame.c:AutoSaveNotFound")
		return false
	}
	if !s.restoreCoopServerPlayer_4DB8BD(playerSavePath) {
		return false
	}
	return s.finishCoopGameLoad_4DB8FD(playerSavePath)
}

// GAME.EXE 004DB8BD, PE32 file offset 0x0DB8BD. Reserve the saved script
// IDs and set the restore flags before reading the server sections.
func (s *Server) restoreCoopServerPlayer_4DB8BD(playerSavePath string) bool {
	firstScriptID, _ := readFirstSaveScriptObjectID_41D090(playerSavePath)
	s.Objs.SetFirstObjectScriptID(server.ObjectScriptID(firstScriptID))
	s.Objs.ResetObjectScriptIDs()
	beginSoloMapRestore()
	return legacy.LoadServerPlayerSave_41A2E0(playerSavePath, server.HostPlayerIndex) != 0
}

// GAME.EXE 004DB8FD, PE32 file offset 0x0DB8FD. Switch to the restored
// map before applying the client sections and clearing the old messages.
func (s *Server) finishCoopGameLoad_4DB8FD(playerSavePath string) bool {
	legacy.Nox_xxx_cliPrepareGameplay1_460E60()
	legacy.Nox_xxx_cliPrepareGameplay2_4721D0()
	host := s.Players.ByInd(server.HostPlayerIndex)
	mapName := host.SaveName()
	mapFile := mapName + ".map"
	s.setCurrentMapFilename_409D70(mapFile)
	setSoloSaveMapPath_4DB270(datapath.Save(common.SaveTmp, mapName, mapFile))
	s.SwitchMap(mapFile)
	noxClient.showBlackScreen_44E0B0(false)
	if legacy.LoadClientPlayerSave_41A480(playerSavePath) == 0 {
		return false
	}
	guiCon.Clear()
	legacy.ResetCenterMessages_445450()
	legacy.Nox_xxx_destroyEveryChatMB_528D60()
	legacy.PrintLocalizedToPlayers("SaveGame.c:GameLoaded")
	return true
}

func beginSoloMapRestore() {
	setRestoreSoloMapPending_4DB220(1)
	setUseSoloSaveMap_4DB230(1)
}

func setRestoreSoloMapPending_4DB220(pending int) {
	soloMapRestore.pending = pending != 0
}

func setUseSoloSaveMap_4DB230(enabled int) {
	soloMapRestore.useSavedMap = enabled != 0
}

func restoreSoloMap_4DB240() bool {
	return soloMapRestore.pending
}

func useSoloSaveMap_4DB250() bool {
	return soloMapRestore.useSavedMap
}

func getSoloSaveMapPath_4DB260() string {
	return soloMapRestore.path
}

func setSoloSaveMapPath_4DB270(path string) {
	soloMapRestore.path = path
}

// GAME.EXE 004DCDE2 advances through the live player list after each save.
func beginQuestShutdownSaves_4DCD40() {
	questHostWasClosedBeforeSaving_751F3C = gameIsClosed()
	serverSetClosed()
	questShutdownAfterSaveTransfers_751F38 = true
	path := datapath.Save("_temp_.dat")
	s := noxServer
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		update := unit.UpdateDataPlayer()
		player := update.Player
		if player.QuestParticipation != 0 && update.QuestSavePending != 1 {
			if savePlayerServerData_41A140(path, player.PlayerIndex()) {
				sendPlayerSaveToClient_41CFA0(path, player.PlayerIndex())
			}
			ifs.Remove(path)
		}
	}
}

// GAME.EXE 004DD024, 004DD044 and 004DD071 read the player from the update
// record again after resolving the save path, saving and removing the file.
func saveAndDisconnectQuestPlayer_4DCFB0(playerUnit *server.Object) {
	s := noxServer
	unit := asObjectS(playerUnit)
	if unit == nil {
		return
	}
	update := unit.UpdateDataPlayer()
	player := update.Player
	if player.Index() == server.HostPlayerIndex {
		return
	}
	if player.QuestParticipation != 0 && update.QuestSavePending != 1 {
		if characterSaveTransferPending_419EE0(player.PlayerIndex()) {
			markQuestDisconnectAfterSave_4D7960(update.Player.Index())
			return
		}
		tempPath := datapath.Save("_temp_.dat")
		disconnectAfterSave := true
		if savePlayerServerData_41A140(tempPath, update.Player.PlayerIndex()) {
			disconnectAfterSave = sendPlayerSaveToClient_41CFA0(tempPath, update.Player.PlayerIndex())
		}
		ifs.Remove(tempPath)
		if disconnectAfterSave {
			markQuestDisconnectAfterSave_4D7960(update.Player.Index())
		}
	} else {
		s.PlayerDisconnect(s.Players.ByInd(player.PlayerIndex()), 4)
	}
}

func markQuestDisconnectAfterSave_4D7960(playerIndex int) {
	*memmap.PtrUint32(0x5D4594, legacy.QuestDisconnectAfterSaveOffset_7504E0) |= 1 << playerIndex
}

func serverPlayerSaveBufferSize_41CC50(path string) int64 {
	f, err := binfile.BinfileOpen(path, binfile.ReadOnly)
	if err != nil {
		networkLogPrintf("computeServerPlayerDataBufferSize: Can't open file '%s': %v\n", path, err)
		return 0
	}
	defer f.Close()
	if err = f.SetKey(crypt.SaveKey); err != nil {
		networkLogPrintf("computeServerPlayerDataBufferSize: Can't key file '%s': %v\n", path, err)
		return 0
	}
	return legacy.CountServerPlayerSaveWireBytes_41CC9F(f)
}

// savePlayerServerData_41A140 validates the player before creating the save.
// GAME.EXE PE32 file offset 0x1A140.
func savePlayerServerData_41A140(path string, playerIndex ntype.PlayerInd) bool {
	s := noxServer
	player := s.Players.ByInd(playerIndex)
	if player == nil {
		return false
	}
	unit := player.PlayerUnit
	if unit == nil {
		networkLogPrintf("SaveServerPlayerData: nil player object\n")
		return false
	}
	info := player.Info()
	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.SaveKey)
	if err != nil {
		networkLogPrintf("SavePlayerData: Can't open file '%s': %v\n", path, err)
		return false
	}
	defer cf.Close() // GAME.EXE 0041A1F7 closes the file before returning success.

	if section, err := legacy.WriteServerPlayerSaveSections_41A1BE(cf, unit, info); err != nil {
		networkLogPrintf("SavePlayerData: Error saving player data '%s': %v\n", section, err)
		return false
	}
	return true
}

// savePlayerClientData_41A230 appends the client sections to a server save.
// GAME.EXE PE32 file offset 0x1A230.
func savePlayerClientData_41A230(path string) bool {
	cf, err := cryptfile.OpenFile(path, cryptfile.Append, crypt.SaveKey)
	if err != nil {
		networkLogPrintf("SavePlayerDataClient: Can't open file '%s': %v\n", path, err)
		return false
	}
	defer cf.Close()

	if legacy.BookRewardActive_45D9B0() != 0 {
		legacy.FinishBookRewardAnimation_45D870()
	}

	if section, err := legacy.AppendClientPlayerSaveSections_41A286(cf); err != nil {
		networkLogPrintf("SavePlayerDataClient: Error saving player data '%s': %v\n", section, err)
		return false
	}
	cf.WriteU32(0) // GAME.EXE 0041A2C1 writes the section terminator.
	return true
}

func sendPlayerSaveToClient_41CFA0(path string, playerIndex ntype.PlayerInd) bool {
	s := noxServer
	if playerIndex < 0 || int(playerIndex) >= len(s.characterSaveGeneration) {
		return false
	}
	if characterSaveTransferPending_419EE0(playerIndex) {
		return false
	}
	size := serverPlayerSaveBufferSize_41CC50(path)
	if size == 0 {
		return false
	}
	f, err := binfile.BinfileOpen(path, binfile.ReadOnly)
	if err != nil {
		saveLog.Printf("SendPlayerSaveDataToClient: Can't open file %q: %v\n", path, err)
		return false
	}
	if err := f.SetKey(crypt.SaveKey); err != nil {
		_ = f.Close()
		saveLog.Printf("SavePlayerOnClient: Unable to key file %q: %v\n", path, err)
		return false
	}
	buf := make([]byte, size)
	f.Read(buf)
	_ = f.Close() // GAME.EXE 0041D043 closes before setting the pending bit.
	generation := s.characterSaveGeneration[playerIndex] + 1
	s.characterSaveGeneration[playerIndex] = generation
	setCharacterSaveTransferPending_419EB0(playerIndex, 1)
	clearPending := func() {
		// A late abort may belong to an earlier transfer on the same player slot.
		if s == noxServer && s.characterSaveGeneration[playerIndex] == generation {
			setCharacterSaveTransferPending_419EB0(playerIndex, 0)
		}
	}
	const act = server.NetXferSavedata
	started := s.NetXferSend(playerIndex, netxfer.Data{
		Action: act,
		Type:   server.NetXferSavedataType,
		Data:   buf,
	}, func() {
		netXferSendDone(act)
	}, func(_ netxfer.Error) {
		clearPending()
		netXferSendAborted(act)
	})
	if !started {
		clearPending()
	}
	return started
}

func finishQuestPlayerSaveTransfer_4DD0B0(playerUnit *server.Object) {
	unit := asObjectS(playerUnit)
	if unit == nil {
		return
	}
	s := noxServer
	player := unit.ControllingPlayer()
	if questDisconnectAfterSave_4D7980(player.Index()) {
		s.PlayerDisconnect(s.Players.ByInd(player.PlayerIndex()), 4)
	} else {
		setCharacterSaveTransferPending_419EB0(player.PlayerIndex(), 0)
		s.SendQuestSaveTransferStatus_4DCF80(player.PlayerIndex(), 0)
	}
}

func questDisconnectAfterSave_4D7980(playerIndex int) bool {
	return (*memmap.PtrUint32(0x5D4594, legacy.QuestDisconnectAfterSaveOffset_7504E0) & (1 << playerIndex)) != 0
}

func campaignStageForSave_450750() byte {
	return memmap.Uint8(0x5D4594, legacy.CampaignSaveStageOffset_69F4A8)
}

func setCoopSaveSlotName_4DB130(name string) {
	coopSave.slotName = name
}

func SaveCoop(name string) {
	SaveCoopX(name, 0)
}

func SaveCoopX(name string, delayFrames int) {
	setCoopSaveSlotName_4DB130(name)
	setCoopSaveRequest_4DB170(true, nil, delayFrames)
}

// processCoopSaveRequest_4D2B6B runs the cooperative save phase of the
// server tick. GAME.EXE PE32 file offsets 0x0D2B6B through 0x0D2CDA.
func (s *Server) processCoopSaveRequest_4D2B6B() {
	host := s.Players.ByInd(server.HostPlayerIndex)
	if host == nil {
		return
	}
	unit := host.PlayerUnit
	if unit == nil || canSaveOrUseCoopExit_4DCC10(unit) != 1 {
		return
	}
	saved := false
	if !unit.Flags().Has(object.FlagDead) {
		s.scriptOnEvent(script.EventMapShutdown)
		noxflags.SetGame(noxflags.GameMapIOInProgress)
		// 004D2BFF reads the active slot after the MapShutdown callbacks.
		saved = saveCoopGame(coopSave.slotName)
		noxflags.UnsetGame(noxflags.GameMapIOInProgress)
		if !saved && noxflags.HasGame(noxflags.GameClient) {
			errorTitle := strMan.GetStringInFile("GUISave.c:SaveErrorTitle", "C:\\NoxPost\\src\\Server\\System\\server.c")
			NewDialogWindow(nil, errorTitle, errorTitle, gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
		}
	}
	// 004D2C6A reads the live exit after the save and its callbacks.
	exit := coopSaveExit_4DB1C0()
	if exitData := exitCollideData4DB600(exit); exitData != nil {
		if saved {
			nextMap, _, _ := strings.Cut(string(exitData.MapName[:]), "\x00")
			savedMapPath, err := nox_client_checkSaveMapExistsTmp(nextMap)
			if err == nil && savedMapPath != "" {
				beginSoloMapRestore()
				setSoloSaveMapPath_4DB270(savedMapPath)
			} else {
				gameLog.Println("check tmp map exists:", err)
			}
			s.SwitchMap(nextMap)
		} else {
			asObjectS(unit).SetPos(types.Pointf{X: exitData.DestinationX, Y: exitData.DestinationY})
		}
	}
	// 004D2CD5 clears the request and retains the exit for post-load cleanup.
	setCoopSaveRequest_4DB170(false, exit, 0)
}

func saveCoopGame(name string) bool {
	if env.IsE2E() {
		defer e2eOnSave(name)
	}
	cancelInventoryAndSpellDrag_478000()
	legacy.Nox_xxx_quickBarClose_4606B0()
	s := noxServer
	pl := s.Players.ByInd(server.HostPlayerIndex)
	if pl == nil {
		return false
	}
	u := pl.PlayerUnit
	if u == nil {
		return false
	}
	if name == "" {
		return false
	}
	if u.Flags().Has(object.FlagDead) {
		return false
	}
	if err := ifs.Mkdir(datapath.Save()); err != nil {
		saveLog.Printf("cannot create common saves dir: %v", err)
		return false
	}
	if _, err := makeSaveDir(common.SaveTmp); err != nil {
		saveLog.Printf("cannot create temp save dir: %v", err)
		return false
	}
	mname := s.getServerMap()
	if err := ifs.Mkdir(datapath.Save(common.SaveTmp, mname)); err != nil {
		saveLog.Printf("cannot create save dir: %v", err)
		return false
	}
	if !createSavePlayerLocation_4DB600(coopSaveExit_4DB1C0()) {
		return false
	}
	mname = s.getServerMap()
	path := datapath.Save(common.SaveTmp, mname, mname+".map")
	if !legacy.SaveMapFile_51E010(path, 0) {
		return false
	}
	s.monstersAllBelongToHost4DB6A0()
	ppath := datapath.Save(common.SaveTmp, common.PlayerFile)
	save := clientCurSave()
	save.Flags &^= 0x8
	if memmap.Uint32(0x5D4594, coopSaveHeaderBit8Offset_751F58) != 0 {
		save.Flags |= 8
	}
	save.Stage = campaignStageForSave_450750()
	// GAME.EXE 004DB4B0 creates and closes the server save. The call at
	// 004DB4C1 reopens it for append after the server write succeeds.
	if !savePlayerServerData_41A140(ppath, pl.PlayerIndex()) || !savePlayerClientData_41A230(ppath) {
		return false
	}
	if name != common.SaveTmp {
		legacy.PrintLocalizedToPlayers("SaveGame.c:AutoSaveComplete")
		if err := copySaveSlot_4DC100(common.SaveTmp, name); err != nil {
			saveLog.Printf("failed to copy save file: %v", err)
			return false
		}
	}
	coopSave.delayFrames = 0
	coopSave.requestFrame = 0
	return true
}

func createSavePlayerLocation_4DB600(exit *server.Object) bool {
	s := noxServer
	host := s.Players.ByInd(server.HostPlayerIndex)
	if host == nil {
		return false
	}
	unit := host.PlayerUnit
	if unit == nil {
		return false
	}
	exitData := exitCollideData4DB600(exit)
	if exit != nil && exitData == nil {
		saveLog.Printf("exit object %p has no collide data", exit)
		return false
	}
	marker := s.NewObjectByTypeID("SaveGameLocation")
	if marker == nil {
		return false
	}
	pos := unit.Pos()
	if exitData != nil {
		pos = types.Pointf{
			X: exitData.DestinationX,
			Y: exitData.DestinationY,
		}
	}
	s.CreateObjectAt(marker, nil, pos)
	s.ObjectsAddPending()
	marker.ScriptIDVal = unit.ScriptIDVal
	var next *server.Object
	for owned := unit.FirstOwned(); owned != nil; owned = next {
		next = owned.NextOwned()
		if owned.Flags().Has(object.FlagActive) {
			owned.SetOwner(marker)
		}
	}
	return true
}

func exitCollideData4DB600(exit *server.Object) *server.ExitCollideData {
	if exit == nil {
		return nil
	}
	return (*server.ExitCollideData)(exit.CollideData)
}
