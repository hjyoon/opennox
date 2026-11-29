package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

type clientUIWordState struct {
	wol_status          uint32
	mouse_primary       uint32
	audio_mask          uint32
	wol_game_data_ready uint32
	create_or_join      uint32
	network_state       uint32
	player_gold         uint32
	shop_active         uint32
	shop_mode           uint32
	dialog_active       uint32
	render_bubbles      uint32
}

var clientUIWords = func() *clientUIWordState {
	state, _ := alloc.New(clientUIWordState{})
	state.audio_mask = 5
	state.render_bubbles = 1
	return state
}()

func Nox_client_gold_4674A0() uint32     { return clientUIWords.player_gold }
func Nox_client_mousePriKey_430AF0() int { return int(int32(clientUIWords.mouse_primary)) }
func Nox_xxx_cursor_430B00() int         { return int(int32(clientUIWords.audio_mask)) }
func Sub_478030() int                    { return int(int32(clientUIWords.shop_active)) }
func Sub_479590() int                    { return int(int32(clientUIWords.shop_mode)) }
func Sub_47A260() int                    { return int(int32(clientUIWords.dialog_active)) }
