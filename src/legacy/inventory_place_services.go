package legacy

import "github.com/opennox/opennox/v1/server"

var (
	PlaceInventoryItem_4F36F0    func(owner, item *server.Object, reportPickup, reportEquip int) bool
	PlaceInventoryItemRaw_4F36F0 func(owner, item *server.Object, reportPickup, reportEquip int32) int32
)
