//go:build aix

#include "local.h"

void nox_openal_call_device_pause(void* proc, ALCdevice* device) {
	((void (ALC_APIENTRY *)(ALCdevice*))proc)(device);
}
