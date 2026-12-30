package legacy

import "github.com/opennox/opennox/v1/client"

func findDraggedInventoryItem(code uint32) *client.Drawable {
	if item := clientInventoryDragged; item != nil && item.NetCode32 == code {
		return item
	}
	return nil
}

func findClientInventoryDrawable_4676D0(code uint32) *client.Drawable {
	if cell, _ := findInventoryCode(code); cell != nil {
		return cell.drawable
	}
	return findDraggedInventoryItem(code)
}

func countItemsInInventoryCodeStack_467700(code uint32) int32 {
	if cell, _ := findInventoryCode(code); cell != nil {
		return int32(cell.count)
	}
	return int32(bool2int(findDraggedInventoryItem(code) != nil))
}
