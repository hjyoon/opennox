package legacy

/*
#include "reward_marker_activate_4f0720.h"
*/
import "C"

//export nox_server_rewardgen_activateMarker_4F0720
func nox_server_rewardgen_activateMarker_4F0720(
	marker *C.nox_object_t,
	stage C.uint32_t,
) *C.nox_object_t {
	s := GetServer().S()
	result := s.RewardMarkerActivateDefault4F0720(
		asObjectS((*nox_object_t)(marker)),
		uint32(stage),
	)
	return (*C.nox_object_t)(asObjectC(result))
}
