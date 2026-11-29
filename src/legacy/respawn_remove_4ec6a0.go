package legacy

/*
typedef struct nox_object_t nox_object_t;
*/
import "C"

//export sub_4EC6A0
func sub_4EC6A0(obj *C.nox_object_t) {
	Nox_xxx_respawnRemove_4EC6A0(asObjectS((*nox_object_t)(obj)))
}
