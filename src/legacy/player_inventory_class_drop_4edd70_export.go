package legacy

/*
#include "player_inventory_class_drop_4edd70.h"
*/
import "C"

//export sub_4EDD70
func sub_4EDD70() C.int {
	return C.int(dropPlayerInventoryClassCall4EDD70())
}
