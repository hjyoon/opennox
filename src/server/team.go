package server

import (
	"encoding/json"
	"image/color"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type TeamDef struct {
	Name  strman.ID
	Title string
	Color color.Color
}

type serverTeams struct {
	highAddresses       bool
	server              *Server
	defs                map[TeamColor]*TeamDef
	Arr                 []Team
	freeNative          func()
	ActiveCnt           int
	teamFlags           map[*Team]*Object
	titlesLoaded_654D64 bool // GAME.EXE 00417C8C tests this latch before reading team titles.

	// Native membership links correspond to GAME.EXE's two PE32 pointer words
	// at Team +0x2C and ObjectTeam +0x00.
	members     map[*Team]map[*ObjectTeam]struct{}
	membership  map[*ObjectTeam]*Team
	memberHeads map[*Team]*ObjectTeam
	memberNext  map[*ObjectTeam]*ObjectTeam
	memberPrev  map[*ObjectTeam]*ObjectTeam

	onCreateOrRemove []func()
}

const (
	TeamNone   = TeamColor(0)
	TeamRed    = TeamColor(1)
	TeamBlue   = TeamColor(2)
	TeamGreen  = TeamColor(3)
	TeamCyan   = TeamColor(4)
	TeamYellow = TeamColor(5)
	TeamViolet = TeamColor(6)
	TeamBlack  = TeamColor(7)
	TeamWhite  = TeamColor(8)
	TeamOrange = TeamColor(9)
)

func (s *serverTeams) init(srv *Server) {
	s.server = srv
	s.defs = map[TeamColor]*TeamDef{
		TeamNone:   {Name: "advserv.wnd:None", Color: nox_color_white_2523948},
		TeamRed:    {Name: "modifier.db:MaterialTeamRedDesc", Color: defaultLightRed_84C9E4},
		TeamBlue:   {Name: "modifier.db:MaterialTeamBlueDesc", Color: defaultSkyBlue_85B7D0},
		TeamGreen:  {Name: "modifier.db:MaterialTeamGreenDesc", Color: defaultLightGreen_852990},
		TeamCyan:   {Name: "modifier.db:MaterialTeamCyanDesc", Color: defaultBlue_85B470},
		TeamYellow: {Name: "modifier.db:MaterialTeamYellowDesc", Color: nox_color_yellow_2589772},
		TeamViolet: {Name: "modifier.db:MaterialTeamVioletDesc", Color: defaultDarkRed_84EB10},
		TeamBlack:  {Name: "modifier.db:MaterialTeamBlackDesc", Color: nox_color_black_2650656},
		TeamWhite:  {Name: "modifier.db:MaterialTeamWhiteDesc", Color: nox_color_white_2523948},
		TeamOrange: {Name: "modifier.db:MaterialTeamOrangeDesc", Color: nox_color_orange_2614256},
	}
	s.reloadTeamTitles_417C94()
	const teamTableSlots = 17 // GAME.EXE 00417C70 clears 17 records of 80 bytes.
	s.Arr, s.freeNative = serverNativeMake(s.highAddresses, []Team{}, teamTableSlots)
	s.teamFlags = make(map[*Team]*Object)
	s.members = make(map[*Team]map[*ObjectTeam]struct{})
	s.membership = make(map[*ObjectTeam]*Team)
	s.memberHeads = make(map[*Team]*ObjectTeam)
	s.memberNext = make(map[*ObjectTeam]*ObjectTeam)
	s.memberPrev = make(map[*ObjectTeam]*ObjectTeam)
}

func (s *serverTeams) free() {
	clear(s.memberHeads)
	clear(s.memberNext)
	clear(s.memberPrev)
	clear(s.members)
	clear(s.membership)
	if s.freeNative != nil {
		s.freeNative()
		s.freeNative = nil
	}
	s.Arr = nil
}

func (s *serverTeams) reloadTeamTitles_417C94() {
	if s.server == nil || s.server.Strings() == nil {
		return
	}
	sm := s.server.Strings()
	for color := TeamNone; color <= TeamOrange; color++ {
		if team := s.defs[color]; team != nil {
			team.Title = sm.GetStringInFile(team.Name, "team.c")
		}
	}
	// The Go server is constructed before the translation table is loaded.
	s.titlesLoaded_654D64 = sm.Loaded()
}

// RefreshLocalizedText updates text cached by loaded game definitions.
func (s *Server) RefreshLocalizedText() {
	s.Teams.reloadTeamTitles_417C94()
	s.Spells.RefreshLocalizedText()
	s.Modif.RefreshLocalizedText()
}

func (s *serverTeams) OnCreateOrRemove(fnc func()) {
	s.onCreateOrRemove = append(s.onCreateOrRemove, fnc)
}

func (s *serverTeams) HookCreateOrRemove() {
	for _, fnc := range s.onCreateOrRemove {
		fnc()
	}
}

func (s *serverTeams) First() *Team { // nox_server_teamFirst_418B10
	for i := 1; i < len(s.Arr); i++ {
		t := &s.Arr[i]
		if t.Active() {
			return t
		}
	}
	return nil
}

func (s *serverTeams) Next(team *Team) *Team { // nox_server_teamNext_418B60
	if team == nil {
		return nil
	}
	for slotIndex := int(team.slotIndex) + 1; slotIndex < len(s.Arr); slotIndex++ {
		nextTeam := &s.Arr[slotIndex]
		if nextTeam.Active() {
			return nextTeam
		}
	}
	return nil
}

func (s *serverTeams) Teams() []*Team {
	var out []*Team
	for it := s.First(); it != nil; it = s.Next(it) {
		out = append(out, it)
	}
	return out
}

func (s *serverTeams) ByPrivateTeamID_418AE0(privateTeamID int) *Team {
	// The C entry supplies an int32, while Go callers also pass uint32 keys.
	word := uint32(privateTeamID)
	if privateTeamID != int(int32(word)) && privateTeamID != int(word) {
		return nil
	}
	for it := s.First(); it != nil; it = s.Next(it) {
		if it.privateTeamID == word {
			return it
		}
	}
	return nil
}

func (s *serverTeams) ByID(teamID TeamID) *Team {
	return s.ByID_418AB0(uint32(teamID))
}

// ByID_418AB0 compares the complete argument with the zero-extended ID at
// team +0x39. GAME.EXE PE32 file offset 0x018AB0.
func (s *serverTeams) ByID_418AB0(teamID uint32) *Team {
	for team := s.First(); team != nil; team = s.Next(team) {
		if uint32(team.ID()) == teamID {
			return team
		}
	}
	return nil
}

// Reset clears the roster and its native-width links as in GAME.EXE 00417C60
// (PE32 0x017C60). The separate count read at 00417DD0 keeps its prior value.
func (s *serverTeams) Reset() {
	clear(s.teamFlags)
	clear(s.members)
	clear(s.membership)
	clear(s.memberHeads)
	clear(s.memberNext)
	clear(s.memberPrev)
	clear(s.Arr)
	if !s.titlesLoaded_654D64 {
		s.reloadTeamTitles_417C94()
	}
}

func (s *serverTeams) ensureMembership() {
	if s.members == nil {
		s.members = make(map[*Team]map[*ObjectTeam]struct{})
	}
	if s.membership == nil {
		s.membership = make(map[*ObjectTeam]*Team)
	}
	if s.memberHeads == nil {
		s.memberHeads = make(map[*Team]*ObjectTeam)
	}
	if s.memberNext == nil {
		s.memberNext = make(map[*ObjectTeam]*ObjectTeam)
	}
	if s.memberPrev == nil {
		s.memberPrev = make(map[*ObjectTeam]*ObjectTeam)
	}
}

// FirstObjectTeam preserves the list head returned by GAME.EXE 00418C60.
func (s *serverTeams) FirstObjectTeam(team *Team) *ObjectTeam {
	return s.memberHeads[team]
}

func (s *serverTeams) NextObjectTeam(value *ObjectTeam) *ObjectTeam {
	return s.NextObjectTeam_418C70(value)
}

// NextObjectTeam_418C70 follows the native equivalent of the PE32 link word.
func (s *serverTeams) NextObjectTeam_418C70(value *ObjectTeam) *ObjectTeam {
	return s.memberNext[value]
}

func (s *serverTeams) unlinkObjectTeam(team *Team, value *ObjectTeam) {
	previous, next := s.memberPrev[value], s.memberNext[value]
	if previous != nil {
		s.memberNext[previous] = next
	} else if s.memberHeads[team] == value {
		if next == nil {
			delete(s.memberHeads, team)
		} else {
			s.memberHeads[team] = next
		}
	}
	if next != nil {
		if previous == nil {
			delete(s.memberPrev, next)
		} else {
			s.memberPrev[next] = previous
		}
	}
	delete(s.memberNext, value)
	delete(s.memberPrev, value)
}

// LinkObject records native team membership without placing a native pointer
// in ObjectTeam.NextMemberPE32. It intentionally leaves the public member count
// untouched: GAME.EXE 004191D0 publishes that count only after its team/UI
// notifications. Call CommitObjectAttach after those notifications.
func (s *serverTeams) LinkObject(value *ObjectTeam, id TeamID) *Team {
	if value == nil {
		return nil
	}
	tm := s.ByID(id)
	if tm == nil {
		return nil
	}
	s.ensureMembership()
	if old := s.membership[value]; old != nil {
		if old == tm {
			value.NextMemberPE32 = 0
			value.ID = tm.ID()
			return tm
		}
		s.DetachObject(value)
	}
	set := s.members[tm]
	if set == nil {
		set = make(map[*ObjectTeam]struct{})
		s.members[tm] = set
	}
	set[value] = struct{}{}
	s.membership[value] = tm
	head := s.memberHeads[tm]
	s.memberNext[value] = head
	delete(s.memberPrev, value)
	if head != nil {
		s.memberPrev[head] = value
	}
	s.memberHeads[tm] = value
	value.NextMemberPE32 = 0
	value.ID = tm.ID()
	tm.memberHeadPE32 = 0
	return tm
}

// CommitObjectAttach publishes the sidecar membership count at the original
// 004191D0 increment point.
func (s *serverTeams) CommitObjectAttach(tm *Team) {
	if tm == nil {
		return
	}
	s.ensureMembership()
	tm.memberHeadPE32 = 0
	tm.memberCount = uint32(len(s.members[tm]))
}

// AttachObject is the immediate form used outside the restored 004191D0
// ordering boundary.
func (s *serverTeams) AttachObject(value *ObjectTeam, id TeamID) *Team {
	tm := s.LinkObject(value, id)
	s.CommitObjectAttach(tm)
	return tm
}

// ContainsObject accepts legacy/map-loaded records by ID even if they were
// created before the sidecar was initialized. Active team identity remains
// the externally observable membership rule.
func (s *serverTeams) ContainsObject(value *ObjectTeam, id TeamID) bool {
	if value == nil || value.ID == 0 || value.ID != id {
		return false
	}
	return s.ByID(id) != nil
}

// ContainsLinkedObject_419180 requires the matching membership record in the
// roster. A team ID read from a map does not by itself link the object.
func (s *serverTeams) ContainsLinkedObject_419180(value *ObjectTeam, id TeamID) bool {
	if value == nil || value.ID != id {
		return false
	}
	team := s.ByID(id)
	return team != nil && s.membership[value] == team
}

func (s *serverTeams) DetachObject(value *ObjectTeam) *Team {
	if value == nil {
		return nil
	}
	s.ensureMembership()
	tm := s.membership[value]
	if tm == nil && value.ID != 0 {
		tm = s.ByID(value.ID)
	}
	if tm != nil {
		s.unlinkObjectTeam(tm, value)
		if set := s.members[tm]; set != nil {
			delete(set, value)
			if len(set) == 0 {
				delete(s.members, tm)
			}
			tm.memberCount = uint32(len(set))
		} else if tm.memberCount != 0 {
			// Compatibility for an object linked by the original loader before
			// native sidecar registration.
			tm.memberCount--
		}
		tm.memberHeadPE32 = 0
	}
	delete(s.membership, value)
	value.NextMemberPE32 = 0
	value.ID = 0
	return tm
}

func (s *serverTeams) DetachAllObjects(tm *Team) {
	if tm == nil {
		return
	}
	s.releaseTeamMemberLinks(tm, true)
	tm.memberHeadPE32 = 0
	tm.memberCount = 0
}

// RetireTeam_418FD4 drops the removed team's member list at GAME.EXE 00418FD4
// (PE32 0x018FD4). Remaining map objects keep their serialized team ID.
func (s *serverTeams) RetireTeam_418FD4(tm *Team) {
	s.releaseTeamMemberLinks(tm, false)
	s.SetTeamFlag(tm, nil)
	tm.Reset()
	s.ActiveCnt--
}

func (s *serverTeams) releaseTeamMemberLinks(tm *Team, clearMembership bool) {
	for value := range s.members[tm] {
		delete(s.membership, value)
		delete(s.memberNext, value)
		delete(s.memberPrev, value)
		if clearMembership {
			value.NextMemberPE32 = 0
			value.ID = 0
		}
	}
	delete(s.members, tm)
	delete(s.memberHeads, tm)
}

func (s *serverTeams) GetTeamColor(t *Team) color.Color {
	if t == nil {
		return nil
	}
	if d, ok := s.defs[t.ColorInd]; ok {
		return d.Color
	}
	return nil
}

func (s *serverTeams) TeamTitle(color TeamColor) string {
	return s.TeamTitle_418C20(uint32(color))
}

// TeamTitle_418C20 matches a complete material index against the DWORD
// keys at 00594548. A miss runs the original lookup for NoTeam at 00418C4B.
// GAME.EXE PE32 file offset 0x018C20.
func (s *serverTeams) TeamTitle_418C20(materialIndex uint32) string {
	color := TeamColor(materialIndex)
	if definition := s.defs[color]; definition != nil && uint32(color) == materialIndex {
		return definition.Title
	}
	return s.server.OriginalLocalizedText_40F1D0("NoTeam", "team.c")
}

func (s *serverTeams) Count() int {
	return s.ActiveCnt
}

// MemberCount returns the native sidecar membership count when available and
// falls back to the legacy public count for map-loaded teams.
func (s *serverTeams) MemberCount(t *Team) int {
	if t == nil {
		return 0
	}
	if members := s.members[t]; members != nil {
		return len(members)
	}
	return int(t.memberCount)
}

func (s *serverTeams) Max() int {
	return len(s.Arr) - 1
}

func (s *serverTeams) getInactive() (*Team, int) {
	for i := 1; i < len(s.Arr); i++ {
		t := &s.Arr[i]
		if !t.Active() {
			return t, i
		}
	}
	return nil, -1
}

func (s *serverTeams) getFreeID() TeamID {
	for i := 1; i < len(s.Arr); i++ {
		ok := true
		for it := s.First(); it != nil; it = s.Next(it) {
			if it.ID() == TeamID(i) {
				ok = false
				break
			}
		}
		if ok {
			return TeamID(i)
		}
	}
	return 0
}

func (s *serverTeams) create(id TeamID) *Team {
	team, slotIndex := s.getInactive()
	delete(s.teamFlags, team)
	team.name[0] = 0
	team.Score = 0
	team.ColorInd = TeamColor(slotIndex)
	team.slotIndex = byte(slotIndex)
	team.active = 1
	team.memberHeadPE32 = 0
	team.memberCount = 0
	team.privateTeamID = 0
	team.nameMode = 0
	if id == 0 {
		id = s.getFreeID()
	}
	team.IDVal = id
	return team
}

// TeamFlag returns the KOTR flag object associated with a team. GAME.EXE kept
// this pointer in the 32-bit word at Team +76; the side table preserves the
// native pointer width without changing the legacy Team prefix.
func (s *serverTeams) TeamFlag(t *Team) *Object {
	if t == nil {
		panic("nil team")
	}
	return s.teamFlags[t]
}

func (s *serverTeams) SetTeamFlag(t *Team, flag *Object) {
	if t == nil {
		panic("nil team")
	}
	if flag == nil {
		delete(s.teamFlags, t)
		return
	}
	if s.teamFlags == nil {
		s.teamFlags = make(map[*Team]*Object)
	}
	s.teamFlags[t] = flag
}

func (s *serverTeams) GetOrCreate(id TeamID) *Team {
	if t := s.ByID(id); t != nil {
		return t
	}
	return s.Create(id)
}

func (s *serverTeams) Create(id TeamID) *Team {
	return s.CreateWithGameFlags(id, noxflags.GetGame)
}

// CreateWithGameFlags reads the match mode after notifying team observers, as
// GAME.EXE does at 00418769.
func (s *serverTeams) CreateWithGameFlags(id TeamID, readFlags func() noxflags.GameFlag) *Team {
	if s.Count() >= s.Max() {
		text := s.server.Strings().GetStringInFile("teamexceed", "team.c")
		s.server.Print(console.ColorRed, text)
		return nil
	}
	t := s.create(id)
	s.ActiveCnt++
	s.HookCreateOrRemove()
	if !readFlags().Has(noxflags.GameModeCoopTeam) {
		text := s.server.Strings().GetStringInFile("teamcreate", "team.c")
		s.server.Print(console.ColorRed, text)
	}
	return t
}

// ResetScores clears team scores in slot order starting at index 1, as at 00417D06.
func (s *serverTeams) ResetScores() {
	for i := 1; i < len(s.Arr); i++ {
		t := &s.Arr[i]
		t.Score = 0
	}
}

func (s *Server) TeamsReset() {
	s.Teams.Reset()
	noxflags.SetGamePlay(noxflags.GameplayAutoAssignTeams)
	noxflags.UnsetGamePlay(noxflags.GameplayTeamDamage)
	noxflags.UnsetGamePlay(noxflags.GameplayUseTeams)
}

// SetTeamScore_419090 stores the absolute score and reports it to peers when hosting.
func (s *Server) SetTeamScore_419090(team *Team, score int) {
	if team == nil {
		return
	}
	team.Score = int32(score)
	if !noxflags.HasGame(noxflags.GameHost) {
		return
	}
	s.sendTeamScore_419090(team, int32(score))
}

// ResetTeamScores_417D00 clears the scores in team slot order.
// GAME.EXE 00417D00 is at PE32 file offset 0x17D00.
func (s *Server) ResetTeamScores_417D00() int {
	s.Teams.ResetScores()
	if !s.GameFlags.Flags_5D53A4.Has(noxflags.GameHost) {
		return 0
	}
	return s.SendTeamPacket(TeamScoreResetOperation)
}

type ObjectTeam struct {
	NextMemberPE32 uint32 // PE32 +0x00. Original next-member pointer written at 00419247.
	ID             TeamID // PE32 +0x04. GAME.EXE 004198C5 reads the team ID for a member report.
	_              [3]byte
}

var (
	_ = [1]struct{}{}[8-unsafe.Sizeof(ObjectTeam{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(ObjectTeam{}.NextMemberPE32)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(ObjectTeam{}.ID)]
)

func (t *ObjectTeam) Has() bool { // nox_xxx_servObjectHasTeam_419130
	return t != nil && t.ID != 0
}

func (t *ObjectTeam) C() unsafe.Pointer {
	return unsafe.Pointer(t)
}

// SameAs compares the two nonzero membership IDs as GAME.EXE does at PE32
// file offset 0x019150.
func (membership *ObjectTeam) SameAs(otherMembership *ObjectTeam) bool {
	if membership == nil || otherMembership == nil {
		return false
	}
	if membership.ID == 0 || otherMembership.ID == 0 {
		return false
	}
	return membership.ID == otherMembership.ID
}

type TeamID byte

type TeamColor byte

type Team struct {
	name           [22]uint16 // PE32 +0x00. UTF-16 name and the reserved word at +0x2A.
	memberHeadPE32 uint32     // PE32 +0x2C. Original member-list head written at 00419249.
	memberCount    uint32     // PE32 +0x30. Published member count for team selection.
	Score          int32      // PE32 +0x34. Written at 004190A2 and read for the team descriptor at 004197D3.
	ColorInd       TeamColor  // PE32 +0x38. GAME.EXE 004197E6 reads the team color and 00493006 stores it on receipt.
	IDVal          TeamID     // PE32 +0x39. GAME.EXE 004197DC reads the team ID used by object membership.
	slotIndex      byte       // PE32 +0x3A. GAME.EXE 00418B69 reads the slot before advancing to the next team.
	_              byte       // PE32 +0x3B. Alignment before privateTeamID.
	privateTeamID  uint32     // PE32 +0x3C. Private roster ID set at 0041883C.
	active         uint32     // PE32 +0x40. Active-team gate read by 00418B10.
	nameMode       uint32     // PE32 +0x44. Name mode stored at 00418823.
	ChatSpawnFlag  *Object    // PE32 +0x48. Map flag for manual team spawns in Chat.
	kotrFlagPE32   uint32     // PE32 +0x4C. Original KotR flag pointer. Go stores the pointer in serverTeams.teamFlags.
}

var (
	_ = [1]struct{}{}[44-unsafe.Offsetof(Team{}.memberHeadPE32)]
	_ = [1]struct{}{}[48-unsafe.Offsetof(Team{}.memberCount)]
	_ = [1]struct{}{}[0x3A-unsafe.Offsetof(Team{}.slotIndex)]
	_ = [1]struct{}{}[60-unsafe.Offsetof(Team{}.privateTeamID)]
	_ = [1]struct{}{}[68-unsafe.Offsetof(Team{}.nameMode)]
)

func (t *Team) Reset() {
	t.name[0] = 0
	t.memberHeadPE32 = 0
	t.memberCount = 0
	t.active = 0
	t.privateTeamID = 0
	t.nameMode = 0
	t.ChatSpawnFlag = nil
	t.kotrFlagPE32 = 0
	t.IDVal = 0
}

func (t *Team) C() unsafe.Pointer {
	return unsafe.Pointer(t)
}

// DefaultIndex returns the physical team slot stored at PE32 +0x3A.
func (t *Team) DefaultIndex() byte { return t.slotIndex }

// SetDefaultIndex sets the physical team slot used by the team iterator.
func (t *Team) SetDefaultIndex(slotIndex byte) { t.slotIndex = slotIndex }

func (t *Team) Name() string {
	return alloc.GoString16S(t.name[:])
}

// NameUTF16 returns the first code unit of the original team record.
func (t *Team) NameUTF16() *uint16 {
	return &t.name[0]
}

// NameCodeUnits copies the PE32 name field along with its reserved final word.
func (t *Team) NameCodeUnits() [22]uint16 { return t.name }

// SetNameUTF16 updates the first 21 words and the mode in the original record.
func (t *Team) SetNameUTF16(source *uint16, mode uint32) {
	i := 0
	for ; i < 20; i++ {
		unit := *(*uint16)(unsafe.Add(unsafe.Pointer(source), 2*i))
		if unit == 0 {
			break
		}
		t.name[i] = unit
	}
	clear(t.name[i:21])
	t.nameMode = mode
}

// NameMode returns the original mode word stored alongside the team name.
func (t *Team) NameMode() uint32 {
	return t.nameMode
}

func (t *Team) SetNameMode(mode uint32) { t.nameMode = mode }

func (t *Team) ID() TeamID {
	return t.IDVal
}

// Ind returns a server team array index.
func (t *Team) Ind() int {
	if t == nil {
		return 0
	}
	return int(t.slotIndex)
}

func (t *Team) PrivateTeamID() int {
	if t == nil {
		return 0
	}
	return int(t.privateTeamID)
}

func (t *Team) SetPrivateTeamID(value uint32) {
	t.privateTeamID = value
}

// DecrementMemberCount updates the published word before the membership unlink.
func (t *Team) DecrementMemberCount() {
	if t.memberCount != 0 {
		t.memberCount--
	}
}

func (t *Team) Active() bool {
	if t == nil {
		return false
	}
	return t.active != 0
}

func (t *Team) SetNameAndMode_418800(name string, mode int) {
	alloc.StrCopy16(t.name[:20], name)
	t.name[20] = 0
	t.nameMode = uint32(mode)
}

type debugTeamInfo struct {
	Ind           int       `json:"ind"`
	Color         TeamColor `json:"color"`
	ID            TeamID    `json:"id"`
	PrivateTeamID int       `json:"ind_60"`
	Name          string    `json:"name"`
}

func (t *Team) dump() *debugTeamInfo {
	if t == nil {
		return nil
	}
	return &debugTeamInfo{
		Ind:           t.Ind(),
		Color:         t.ColorInd,
		ID:            t.ID(),
		PrivateTeamID: t.PrivateTeamID(),
		Name:          t.Name(),
	}
}

func (t *Team) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.dump())
}
