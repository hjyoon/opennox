package legacy

/*
typedef struct nox_object_t nox_object_t;
*/
import "C"

//export sub_4EC6A0
func sub_4EC6A0(worldObject *C.nox_object_t) {
	removeItemRespawnRecordNative_4EC6A0(asObjectS((*nox_object_t)(worldObject)))
}
