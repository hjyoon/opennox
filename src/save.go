package opennox

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/env"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	crypt "github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	dword_5d4594_1563044           = false
	dword_5d4594_1563064           = false
	dword_5d4594_1563048           = false
	dword_5d4594_825756            = false
	nox_xxx_serverIsClosing_825764 = false
	dword_5d4594_1563080           = false
	dword_5d4594_1563084           unsafe.Pointer
	dword_5d4594_825752            = 0
	dword_5d4594_1563092           uint32
	dword_5d4594_825768            uint32
	dword_5d4594_1563088           uint32
	dword_5d4594_1559960           string
	saveName1557900                string
)

func clientLoadCoopGame(name string) bool {
	legacy.Nox_xxx_mapLoadOrSaveMB_4DCC70(1)
	noxflags.SetGame(noxflags.GameFlag28)
	serviceAudioDuringBlockingWork_43F140(500)
	res := loadCoopGame(name)
	serviceDigitalAudio_43F1A0()
	noxflags.UnsetGame(noxflags.GameFlag28)
	*memmap.PtrUint32(0x5D4594, 1563068) = noxServer.Frame()
	return res
}

func makeSaveDir(name string) (string, error) {
	dir := datapath.Save(name)
	err := ifs.Mkdir(dir)
	return dir, err
}

func deleteSaveDir(name string, rmdir bool) error {
	if name == "" {
		return nil
	}
	saveDir := datapath.Save(name)
	if err := ifs.RemoveAll(saveDir); err != nil {
		return err
	}
	// TODO: this should actually only remove the player file and map dirs; we just remove the whole dir instead
	//       implement it properly later, if it makes any difference
	if !rmdir {
		if err := ifs.Mkdir(saveDir); err != nil {
			return err
		}
	}
	return nil
}

func copySaveDir(from, to string) error {
	fromDir := datapath.Save(from)
	if err := deleteSaveDir(to, true); err != nil {
		return err
	}
	toDir, err := makeSaveDir(to)
	if err != nil {
		return err
	}
	// TODO: this should actually only copy the player file and map dirs; we just copy the whole dir instead
	//       implement it properly later, if it makes any difference
	return ifs.CopyDir(fromDir, toDir)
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
		if sub_41A000_check0(fname)&flag != 0 {
			cnt++
		}
	}
	return cnt, nil
}

func sub_41A000_check0(path string) byte {
	path = ifs.Denormalize(path)
	save, freeSave := alloc.Make([]byte{}, 1280)
	defer freeSave()
	legacy.Sub_41A000(path, (*server.SaveGameInfo)(unsafe.Pointer(&save[0])))
	return save[0]
}

func clientSavePlayerChar(path string, data []byte) int {
	const expSize = 216 // TODO: limit was *getMemIntPtr(0x587000, 55984) == 700, see #304
	if !noxflags.HasGame(noxflags.GameHost) && len(data) < expSize {
		str := strMan.GetStringInFile("Wol.c:WolApierror", "XferPlyr.c")
		noxConsole.Print(console.ColorBlue, str)
		nox_xxx_printCentered_445490(str)
		saveLog.Printf("SavePlayerOnClient: Error - character file too small %q (%d vs %d)\n", path, len(data), expSize)
		return 0
	}

	ifs.MkdirAll(datapath.Save())

	f, err := binfile.BinfileOpen(path, binfile.WriteOnly)
	if err != nil {
		saveLog.Printf("SavePlayerOnClient: Unable to open file %q\n", path)
		return 0
	}
	if err := f.SetKey(crypt.SaveKey); err != nil {
		_ = f.Close()
		saveLog.Printf("SavePlayerOnClient: Unable to key file %q: %v\n", path, err)
		return 0
	}
	if len(data) != 0 {
		f.Write(data)
	}
	f.Close()

	save := clientCurSave()
	if noxflags.HasGame(noxflags.GameModeQuest) {
		save.Stage = byte(legacy.Get_dword_5d4594_1049844())
	} else {
		save.Stage = 0
	}
	if !savePlayerClientData(path) {
		networkLogPrint("SavePlayerOnClient: Unable to save client data to file\n")
		return 0
	}
	str := strMan.GetStringInFile("CharacterSaved", "XferPlyr.c")
	noxConsole.Print(console.ColorBlue, str)
	nox_xxx_printCentered_445490(str)
	return 1
}

func sub_4DB100() {
	dword_5d4594_1563080 = false
	dword_5d4594_1563084 = nil
	legacy.Set_dword_5d4594_1563096(0)
	dword_5d4594_1563064 = false
	dword_5d4594_1563092 = 0
	dword_5d4594_1563088 = 0
	*memmap.PtrUint32(0x5D4594, 1563072) = 0
	*memmap.PtrUint32(0x5D4594, 1563068) = 0
}

func nox_xxx_gameGet_4DB1B0() bool {
	return dword_5d4594_1563080
}

func sub_4DCC90() int {
	v := 1
	if !dword_5d4594_1563080 {
		v = bool2int(dword_5d4594_1563092 != 0)
	}
	return v
}

func sub_4DB1C0() unsafe.Pointer {
	return dword_5d4594_1563084
}

func sub_4DCBF0(a1 int) {
	dword_5d4594_1563064 = a1 != 0
}

func sub_446060() {
	dword_5d4594_825768 = 0
}

func sub_446030() bool {
	return dword_5d4594_825768 != 0
}

func sub_446090() bool {
	return dword_5d4594_825752 == 0
}

func sub_4460B0() bool {
	return dword_5d4594_825756
}

func sub_4460A0(a1 int) {
	dword_5d4594_825756 = a1 != 0
}

func serverQuitAck() {
	dword_5d4594_825752--
	if dword_5d4594_825752 == 0 {
		sub_446380()
	}
}

func netXferSendAborted(act netxfer.Action) {
	switch act {
	case server.NetXferSavedata:
		if sub_446030() {
			serverQuitAck()
			if sub_446090() {
				nox_game_exit_xxx2()
				sub_446060()
			}
		}
	case server.NetXferSaveServer:
		nox_game_exit_xxx2()
	}
}

func netXferSendDone(act netxfer.Action) {
	if act == server.NetXferSavedata && sub_446030() {
		serverQuitAck()
		if sub_446090() {
			nox_game_exit_xxx2()
			sub_446060()
		}
	}
}

func netXferLocal(data netxfer.Data) {
	xferDataCallback40AF90(server.HostPlayerIndex, data)
	netXferSendDone(data.Action)
}

func nox_xxx_serverIsClosing_446180() int {
	return bool2int(nox_xxx_serverIsClosing_825764)
}

func nox_xxx_serverIsClosing446180() bool {
	return nox_xxx_serverIsClosing_825764
}

func sub_446140() {
	nox_xxx_serverIsClosing_825764 = true
	if noxflags.HasGame(noxflags.GameModeQuest) {
		if noxflags.HasGame(noxflags.GameHost) {
			noxServer.sub_4D6B10(false)
		}
	}
}

func sub_4DCE30() {
	if !dword_5d4594_1563048 {
		serverSetOpen()
	}
	sub_446140()
}

func sub_419F00() bool {
	return *memmap.PtrUint32(0x5D4594, 527716) != 0
}

func sub_419EB0(i ntype.PlayerInd, val int) {
	if val == 1 {
		*memmap.PtrUint32(0x5D4594, 527716) |= 1 << i
	} else {
		*memmap.PtrUint32(0x5D4594, 527716) &^= 1 << i
	}
}

func sub_419EE0(a1 ntype.PlayerInd) bool {
	return (*memmap.PtrUint32(0x5D4594, 527716) & (1 << a1)) != 0
}

func sub_4DCC10(u *server.Object) int {
	v := true
	if dword_5d4594_1563092 != 0 && dword_5d4594_1563092+dword_5d4594_1563088 > u.Server().Frame() {
		v = false
	}
	if (*server.PlayerUpdateData)(u.UpdateData).DialogWith != nil {
		v = false
	}
	if u.Flags().Has(object.FlagNoUpdate) {
		v = false
	}
	if u.Flags().Has(object.FlagDead) {
		v = false
	}
	if legacy.Sub_45D9B0() == 1 {
		return 0
	}
	return bool2int(v)
}

func sub_4DCE00() {
	if dword_5d4594_1563044 {
		if !sub_419F00() {
			sub_4DCE30()
			dword_5d4594_1563044 = false
		}
	}
}

func xferSet446520(i int, data []byte) {
	xferFree446580(i)
	if len(data) == 0 {
		return
	}
	buf, _ := alloc.Make([]byte{}, len(data))
	copy(buf, data)
	ptr := unsafe.Pointer(&buf[0])
	legacy.SetXferBuffer446520(i, ptr)
	*memmap.PtrPtr(0x5D4594, 826056+4*uintptr(i)) = ptr
	*memmap.PtrUint32(0x5D4594, 826048+4*uintptr(i)) = uint32(len(buf))
	*memmap.PtrUint32(0x5D4594, 826064+4*uintptr(i)) = 1
}

func xferFree446580(i int) {
	ptrSlot := memmap.PtrPtr(0x5D4594, 826056+4*uintptr(i))
	ptr := legacy.GetXferBuffer446520(i)
	if ptr == nil {
		ptr = *ptrSlot
	}
	if ptr != nil {
		alloc.FreePtr(ptr)
	}
	legacy.SetXferBuffer446520(i, nil)
	*ptrSlot = nil
	*memmap.PtrUint32(0x5D4594, 826056+4*uintptr(i)) = 0
	*memmap.PtrUint32(0x5D4594, 826048+4*uintptr(i)) = 0
	*memmap.PtrUint32(0x5D4594, 826064+4*uintptr(i)) = 0
}

func xferDataCallback(conn server.XferConn, data netxfer.Data) {
	ind := conn.Conn.Player()
	xferDataCallback40AF90(ind, data)
}

func xferDataCallback40AF90(ind ntype.PlayerInd, data netxfer.Data) {
	s := noxServer
	if s.NetXferHandle(ind, data) {
		return
	}
	switch data.Action {
	case server.NetXferMOTD:
		xferSet446520(1, data.Data)
	case server.NetXferSavedata:
		path := clientCurSave().Path()
		clientSavePlayerChar(path, data.Data)
		if noxflags.HasGame(noxflags.GameModeQuest) {
			if sub_4460B0() {
				sub_446140()
			} else {
				netSendGauntlet()
			}
		} else if sub_446030() && sub_446090() {
			nox_game_exit_xxx2()
			sub_446060()
		}
	case server.NetXferSaveServer:
		path := datapath.Save("_temp_.dat")
		if nox_xxx_SavePlayerDataFromClient_41CD70(path, data.Data) {
			if s.nox_xxx_isQuest_4D6F50() && ind == server.HostPlayerIndex {
				sub4DCEE0(path)
			} else {
				res := legacy.Nox_xxx_cliPlrInfoLoadFromFile_41A2E0(path, ind)
				if noxflags.HasGame(noxflags.GameModeQuest) {
					if res != 0 {
						if pl := s.Players.ByInd(ind); pl != nil {
							if u := pl.PlayerUnit; u != nil {
								ud := u.UpdateDataPlayer()
								ud.QuestSavePending = 0
							}
						}
					} else {
						s.PlayerDisconnectByInd(ind, 4)
					}
				}
				ifs.Remove(path)
			}
		} else if noxflags.HasGame(noxflags.GameModeQuest) && ind != server.HostPlayerIndex {
			s.PlayerDisconnectByInd(ind, 4)
		}
	}
}

func nox_xxx_SavePlayerDataFromClient_41CD70(path string, data []byte) bool {
	f, err := binfile.BinfileOpen(path, binfile.WriteOnly)
	if err != nil {
		saveLog.Printf("SavePlayerDataFromClient: Can't open file %q: %v\n", path, err)
		return false
	}
	defer f.Close()
	if err := f.SetKey(crypt.SaveKey); err != nil {
		saveLog.Printf("SavePlayerDataFromClient: Can't key file %q: %v\n", path, err)
		return false
	}
	if len(data) != 0 {
		f.Write(data)
	}
	return true
}

func (s *Server) sub_4DB9C0() {
	var next *server.Object
	for it := s.Objs.First(); it != nil; it = next {
		next = it.Next()
		if legacy.IsUnit_4E5B50(it) != 0 {
			asObjectS(it).Delete()
		}
	}
	next = nil
	for it := s.Objs.MissileList; it != nil; it = next {
		next = it.Next()
		if legacy.IsCoopPlayerPixie_4E5B80(it) != 0 {
			asObjectS(it).Delete()
		}
	}
}

func sub_4738D0() int {
	legacy.Nox_xxx_bookHideMB_45ACA0(1)
	return 1
}

func loadCoopGame(name string) bool {
	if name == "" {
		return false
	}
	if noxflags.HasGame(noxflags.GameClient) && sub_4738D0() == 0 {
		return false
	}
	s := noxServer
	s.sub_4DB9C0()
	if name != common.SaveTmp && copySaveDir(name, common.SaveTmp) != nil {
		return false
	}
	path := datapath.Save(common.SaveTmp, common.PlayerFile)
	if _, err := ifs.Stat(path); os.IsNotExist(err) {
		str := strMan.GetStringInFile("AutoSaveNotFound", "SaveGame.c")
		legacy.PrintToPlayers(str)
		return false
	}
	v5, _ := readFirstSaveScriptObjectID_41D090(path)
	s.Objs.SetFirstObjectScriptID(server.ObjectScriptID(v5))
	s.Objs.ResetObjectScriptIDs()
	nox_xxx_gameSetSwitchSolo_4DB220(1)
	nox_xxx_gameSetNoMPFlag_4DB230(1)
	if legacy.Nox_xxx_cliPlrInfoLoadFromFile_41A2E0(path, server.HostPlayerIndex) == 0 {
		return false
	}
	legacy.Nox_xxx_cliPrepareGameplay1_460E60()
	legacy.Nox_xxx_cliPrepareGameplay2_4721D0()
	pl := s.Players.ByInd(server.HostPlayerIndex)
	pl.Name()
	mname := pl.SaveName()
	s.nox_xxx_gameSetMapPath_409D70(mname + ".map")
	dword_5d4594_1559960 = datapath.Save(common.SaveTmp, mname, mname+".map")
	s.SwitchMap(mname + ".map")
	nox_xxx_cliPlayMapIntro_44E0B0(0)
	if legacy.Nox_xxx_plrLoad_41A480(path) == 0 {
		return false
	}
	guiCon.Clear()
	legacy.Sub_445450()
	legacy.Nox_xxx_destroyEveryChatMB_528D60()
	str := strMan.GetStringInFile("GameLoaded", "C:\\NoxPost\\src\\Server\\Xfer\\SaveGame\\SaveGame.c")
	legacy.PrintToPlayers(str)
	return true
}

func nox_xxx_gameSetSoloSavePath_4DB270(a1 string) {
	dword_5d4594_1559960 = a1
}

func sub_4DCD40() {
	dword_5d4594_1563048 = gameIsClosed()
	serverSetClosed()
	dword_5d4594_1563044 = true
	path := datapath.Save("_temp_.dat")
	for _, u := range noxServer.Players.ListUnits() {
		ud := u.UpdateDataPlayer()
		pl := ud.Player
		if pl.QuestParticipation != 0 && ud.QuestSavePending != 1 {
			if savePlayerServerData(path, pl.PlayerIndex()) {
				sub41CFA0(path, pl.PlayerIndex())
			}
			ifs.Remove(path)
		}
	}
}

func sub_4DCFB0(a1p *server.Object) {
	s := noxServer
	u := asObjectS(a1p)
	if u == nil {
		return
	}
	ud := u.UpdateDataPlayer()
	pl := ud.Player
	if pl.Index() == server.HostPlayerIndex {
		return
	}
	if pl.QuestParticipation != 0 && ud.QuestSavePending != 1 {
		if sub_419EE0(pl.PlayerIndex()) {
			nox_xxx_player_4D7960(pl.Index())
			return
		}
		FileName := datapath.Save("_temp_.dat")
		v2 := true
		if savePlayerServerData(FileName, pl.PlayerIndex()) {
			v2 = sub41CFA0(FileName, pl.PlayerIndex())
		}
		ifs.Remove(FileName)
		if v2 {
			nox_xxx_player_4D7960(pl.Index())
		}
	} else {
		s.PlayerDisconnect(s.Players.ByInd(pl.PlayerIndex()), 4)
	}
}

func nox_xxx_player_4D7960(a1 int) {
	*memmap.PtrUint32(0x5D4594, 1556300) |= 1 << a1
}

var playerSaveSects = []struct {
	name string
	ind  int
	fnc  func(cf *cryptfile.CryptFile, u *server.Object, pinfo *server.PlayerInfo) error
}{
	{"Attrib Data", 2, legacy.Sub_41A590},
	{"Status Data", 3, legacy.Sub_41AA30},
	{"Inventory Data", 4, legacy.Sub_41AC30},
	{"FieldGuide Data", 8, legacy.Nox_xxx_guiFieldbook_41B420},
	{"Spellbook Data", 5, legacy.Nox_xxx_guiSpellbook_41B660},
	{"Enchantment Data", 6, legacy.Nox_xxx_guiEnchantment_41B9C0},
	{"Journal Data", 9, legacy.Sub_41BEC0},
	{"Game Data", 10, legacy.Sub_41C080},
	{"PAD_DATA", 11, func(cf *cryptfile.CryptFile, _ *server.Object, _ *server.PlayerInfo) error {
		if cf.ReadWriteAlign() == 0 {
			return errors.New("alignment failed")
		}
		return nil
	}},
}

var playerSaveCliSects = []struct {
	name string
	ind  int
	fnc  func(cf *cryptfile.CryptFile) error
}{
	{"GUI Data", 7, legacy.Sub_41C280},
	{"File Info Data", 1, legacy.Nox_xxx_parseFileInfoData_41C3B0},
	{"Music Data", 12, legacy.SaveMusicSection_41C780},
}

func nox_xxx_computeServerPlayerDataBufferSize_41CC50(path string) int64 {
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
	sz := int64(0)
	var buf [4]byte
	for {
		_, err := io.ReadFull(f, buf[:4])
		if err != nil {
			break
		}
		id := int(binary.LittleEndian.Uint32(buf[:4]))
		if id == 0 {
			sz += 4
			break
		}
		off1, _ := f.Seek(0, io.SeekCurrent)

		_, err = f.ReadAligned(buf[:4])
		if err != nil {
			break
		}
		ssz := int64(binary.LittleEndian.Uint32(buf[:4]))
		off2, _ := f.Seek(0, io.SeekCurrent)
		doff := off2 - off1
		for _, sec := range playerSaveSects {
			if id == sec.ind {
				sz += ssz + doff + 4
				break
			}
		}
		f.FileSeek(ssz, io.SeekCurrent)
	}
	return sz
}

func savePlayerData(path string, ind ntype.PlayerInd) bool {
	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.SaveKey)
	if err != nil {
		networkLogPrintf("SavePlayerData: Can't open file '%s': %v\n", path, err)
		return false
	}
	defer cf.Close()

	if !savePlayerServerDataTo(cf, ind) {
		return false
	}
	if !savePlayerClientDataTo(cf) {
		return false
	}
	return true
}

func savePlayerServerData(path string, ind ntype.PlayerInd) bool {
	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.SaveKey)
	if err != nil {
		networkLogPrintf("SavePlayerData: Can't open file '%s': %v\n", path, err)
		return false
	}
	defer cf.Close()

	return savePlayerServerDataTo(cf, ind)
}

func savePlayerServerDataTo(cf *cryptfile.CryptFile, ind ntype.PlayerInd) bool {
	s := noxServer
	pl := s.Players.ByInd(ind)
	if pl == nil {
		return false
	}
	u := pl.PlayerUnit
	if u == nil {
		networkLogPrintf("SaveServerPlayerData: nil player object\n")
		return false
	}
	pinfo := pl.Info()

	for _, sec := range playerSaveSects {
		cf.WriteU32(uint32(sec.ind))
		cf.SectionStart()
		err := sec.fnc(cf, u, pinfo)
		cf.SectionEnd()
		if err != nil {
			networkLogPrintf("SavePlayerData: Error saving player data '%s': %v\n", sec.name, err)
			return false
		}
	}
	return true
}

func savePlayerClientData(path string) bool {
	cf, err := cryptfile.OpenFile(path, cryptfile.Append, crypt.SaveKey)
	if err != nil {
		networkLogPrintf("SavePlayerDataClient: Can't open file '%s': %v\n", path, err)
		return false
	}
	defer cf.Close()

	return savePlayerClientDataTo(cf)
}

func savePlayerClientDataTo(cf *cryptfile.CryptFile) bool {
	if legacy.Sub_45D9B0() != 0 {
		legacy.Sub_45D870()
	}

	for _, sec := range playerSaveCliSects {
		cf.WriteU32(uint32(sec.ind))
		cf.SectionStart()
		err := sec.fnc(cf)
		cf.SectionEnd()
		if err != nil {
			networkLogPrintf("SavePlayerDataClient: Error saving player data '%s': %v\n", sec.name, err)
			return false
		}
	}
	cf.WriteU32(0) // TODO: is it required?
	return true
}

func sub41CFA0(a1 string, a2 ntype.PlayerInd) bool {
	if sub_419EE0(a2) {
		return false
	}
	sz := nox_xxx_computeServerPlayerDataBufferSize_41CC50(a1)
	if sz == 0 {
		return false
	}
	f, err := binfile.BinfileOpen(a1, binfile.ReadOnly)
	if err != nil {
		saveLog.Printf("SendPlayerSaveDataToClient: Can't open file %q: %v\n", a1, err)
		return false

	}
	defer f.Close()
	if err := f.SetKey(crypt.SaveKey); err != nil {
		saveLog.Printf("SavePlayerOnClient: Unable to key file %q: %v\n", a1, err)
		return false
	}
	buf, free := alloc.Make([]byte{}, sz)
	defer free()

	f.Read(buf)
	sub_419EB0(a2, 1)
	const act = server.NetXferSavedata
	noxServer.NetXferSend(a2, netxfer.Data{
		Action: act,
		Type:   server.NetXferSavedataType,
		Data:   buf,
	}, func() {
		netXferSendDone(act)
	}, func(_ netxfer.Error) {
		netXferSendAborted(act)
	})
	return true
}

func sub_4DD0B0(a1p *server.Object) {
	u := asObjectS(a1p)
	if u == nil {
		return
	}
	s := noxServer
	pl := u.ControllingPlayer()
	if nox_xxx_player_4D7980(pl.Index()) {
		s.PlayerDisconnect(s.Players.ByInd(pl.PlayerIndex()), 4)
	} else {
		sub_419EB0(pl.PlayerIndex(), 0)
		s.Nox_xxx_sendGauntlet_4DCF80(pl.PlayerIndex(), 0)
	}
}

func nox_xxx_player_4D7980(a1 int) bool {
	return (*memmap.PtrUint32(0x5D4594, 1556300) & (1 << a1)) != 0
}

func sub_450750() byte {
	return memmap.Uint8(0x5D4594, 831252)
}

func setSaveFileName(s string) {
	saveName1557900 = s
}

func SaveCoop(name string) {
	SaveCoopX(name, 0)
}

func SaveCoopX(name string, a3 int) {
	setSaveFileName(name)
	sub_4DB170(true, nil, a3)
}

func saveCoopGame(name string) bool {
	if env.IsE2E() {
		defer e2eOnSave(name)
	}
	sub_478000()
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
	if !nox_xxx_saveMakePlayerLocation_4DB600(dword_5d4594_1563084) {
		return false
	}
	mname = s.getServerMap()
	path := datapath.Save(common.SaveTmp, mname, mname+".map")
	if !legacy.Nox_xxx_mapSaveMap_51E010(path, 0) {
		return false
	}
	s.monstersAllBelongToHost4DB6A0()
	ppath := datapath.Save(common.SaveTmp, common.PlayerFile)
	save := clientCurSave()
	save.Flags &^= 0x8
	if memmap.Uint32(0x5D4594, 1563076) != 0 {
		save.Flags |= 8
	}
	save.Stage = sub_450750()
	if !savePlayerData(ppath, pl.PlayerIndex()) {
		return false
	}
	if name != common.SaveTmp {
		str := strMan.GetStringInFile("AutoSaveComplete", "SaveGame.c")
		legacy.PrintToPlayers(str)
		if err := copySaveDir(common.SaveTmp, name); err != nil {
			saveLog.Printf("failed to copy save file: %v", err)
			return false
		}
	}
	dword_5d4594_1563092 = 0
	dword_5d4594_1563088 = 0
	return true
}

func nox_xxx_saveMakePlayerLocation_4DB600(a1 unsafe.Pointer) bool {
	s := noxServer
	pl := s.Players.ByInd(server.HostPlayerIndex)
	if pl == nil {
		return false
	}
	u := pl.PlayerUnit
	if u == nil {
		return false
	}
	data := exitCollideData4DB600(a1)
	if a1 != nil && data == nil {
		saveLog.Printf("exit object %p has no collide data", a1)
		return false
	}
	obj := s.NewObjectByTypeID("SaveGameLocation")
	if obj == nil {
		return false
	}
	pos := u.Pos()
	if data != nil {
		pos = types.Pointf{
			X: data.DestinationX,
			Y: data.DestinationY,
		}
	}
	s.CreateObjectAt(obj, nil, pos)
	s.ObjectsAddPending()
	obj.ScriptIDVal = u.ScriptIDVal
	var next *server.Object
	for it := u.FirstOwned(); it != nil; it = next {
		next = it.NextOwned()
		if it.Flags().Has(object.FlagActive) {
			it.SetOwner(obj)
		}
	}
	return true
}

func exitCollideData4DB600(ptr unsafe.Pointer) *server.ExitCollideData {
	if ptr == nil {
		return nil
	}
	return (*server.ExitCollideData)((*server.Object)(ptr).CollideData)
}
