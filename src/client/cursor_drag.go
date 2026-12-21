package client

// StoreDraggedSpell_477640 records the icon and the source of the drag.
func (c *Client) StoreDraggedSpell_477640(spellID uint32, source int32) {
	c.draggedSpellID_6E037C = spellID
	c.draggedSpellSource_6E0380 = source
}

func (c *Client) ClearDraggedSpell_477660() {
	c.draggedSpellID_6E037C = 0
	c.draggedSpellSource_6E0380 = 0
}

func (c *Client) DraggedSpellSource_477670() int32 {
	return c.draggedSpellSource_6E0380
}

func (c *Client) DraggedSpellID() uint32 {
	return c.draggedSpellID_6E037C
}

func (c *Client) DraggedItem_477680() *Drawable {
	return c.draggedItem_6E0378
}

func (c *Client) SetDraggedItem_477690(item *Drawable) {
	c.draggedItem_6E0378 = item
}

func (c *Client) ClearDraggedItem_4776A0() {
	c.draggedItem_6E0378 = nil
}
