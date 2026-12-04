package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

type worldWordState struct {
	wolSelectedLoginRecordIndex_595A8C uint32 // GAME.EXE 0x41FC2F stores the current login slot.
	buff_iteration_count               uint32
	wolServiceCallsDisabled_5D707C     uint32 // GAME.EXE 0x40D259 checks this before calling the WOL service.
	death_message_word_1203836         uint32
	death_message_word_1203840         uint32
	nearby_server_count                uint32
	map_effect_word_1313740            uint32
	map_effect_word_1313788            uint32
	chakram_selected_word              uint32
	scriptWideStringCount_75AE20       uint32 // GAME.EXE 0x512E98 advances the wide string table count.
	object_trace_word                  uint32
	server_subflags                    uint32
	team_entries_limit                 uint32
	local_player_color                 uint32
	nextMapPolygonIndex_595BC0         uint32 // GAME.EXE 00421157 advances the polygon allocation limit.
}

var worldWordStorage = func() *worldWordState {
	// The settings comparisons read up to 16 bytes on either side of a word.
	allocation, _ := alloc.New(struct {
		before [16]byte
		state  worldWordState
		after  [16]byte
	}{})
	state := &allocation.state
	state.wolSelectedLoginRecordIndex_595A8C = 0xffffffff
	state.buff_iteration_count = 0x1d
	state.nextMapPolygonIndex_595BC0 = 0x1
	return state
}()

func Get_dword_5d4594_2488620() uint32 {
	return worldWordStorage.object_trace_word
}

func Set_dword_5d4594_2488620(v uint32) {
	worldWordStorage.object_trace_word = v
}
