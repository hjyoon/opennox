//go:build !cgo

package legacy

type mapgenDecorChar = byte
type mapgenDecorByte = uint8
type mapgenDecorInt = int32
type mapgenDecorFloat = float32
type mapgenDecorAddress = uintptr

type mapgenDecorEntry struct {
	_type              uint32
	name               [60]byte
	density_enabled    uint32
	min_count          int32
	max_count          int32
	density            float32
	choices_token      uint32
	foreach_token      uint32
	next_token         uint32
	shuffle_next_token uint32
	shuffle_prev_token uint32
}

type mapgenDecorSet struct {
	min_count      int32
	max_count      int32
	entries_token  uint32
	entry_count    uint32
	shares_entries uint32
	next_token     uint32
}

type mapgenDecorDefinition struct {
	name              [60]byte
	room_type         uint32
	constraint_mask   uint8
	occur_limit       uint8
	exhausted         uint8
	must_occur        uint8
	occurred          uint8
	reserved          [3]uint8
	frequency         uint32
	min_room_size     int32
	max_room_size     int32
	wall_floors_token uint32
	wall_floor_count  uint32
	decor_sets_token  uint32
	decor_set_count   uint32
	door_name         [60]byte
	double_door_name  [60]byte
	next_token        uint32
}

type mapgenDecorFill struct {
	_type       uint32
	object_name [60]byte
	tile_name   [60]byte
	next_token  uint32
}

type mapgenWallFloor struct {
	wall_name   [60]byte
	floor_name  [60]byte
	fills_token uint32
	next_token  uint32
}

type mapgenItemSetEntry struct {
	lookup_name     [60]byte
	object_name     [60]byte
	modifier_tokens [4]uint32
	modifier_counts [4]uint32
	next_token      uint32
}
