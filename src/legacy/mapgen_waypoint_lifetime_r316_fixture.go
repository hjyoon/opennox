package legacy

/*
#include "GAME5_2.h"
#include <stdlib.h>

static nox_waypoint_t* nox_fixture_crt_waypoint(void) {
	nox_waypoint_t* p = calloc(1, sizeof(*p));
	if (p != NULL) {
		p->flags = 0x1000000;
	}
	return p;
}
*/
import "C"

import "github.com/opennox/opennox/v1/server"

func mapgenWaypointRaw316() *server.Waypoint {
	return asWaypointS(C.nox_fixture_crt_waypoint())
}

func mapgenWaypointEntry316() *server.Waypoint {
	return asWaypointS(C.sub_579E70())
}
