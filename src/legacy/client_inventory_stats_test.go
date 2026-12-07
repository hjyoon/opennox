package legacy

import (
	"runtime"
	"testing"

	"github.com/opennox/opennox/v1/client"
)

func TestInventoryWeightUsesStorageRows(t *testing.T) {
	oldGrid := *inventoryGrid
	t.Cleanup(func() { *inventoryGrid = oldGrid })
	clear(inventoryGrid[:])

	items := [...]client.Drawable{{Weight: 7}, {Weight: 5}, {Weight: 13}}
	*saveInventoryCell(0, 0) = inventoryCell{drawable: &items[0], count: 2}
	*saveInventoryCell(19, 3) = inventoryCell{drawable: &items[1], count: 3}
	for column := range 4 {
		*saveInventoryCell(20, column) = inventoryCell{drawable: &items[2], count: 1}
	}

	got := sumInventoryWeight_46425B()
	runtime.KeepAlive(&items)
	if got != 29 {
		t.Fatalf("inventory weight = %d, want 29 from the first and last storage rows", got)
	}
}
