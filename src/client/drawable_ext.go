package client

import "image/color"

type clientDrawablesExt struct {
	c          *clientDrawables
	byDrawable map[*Drawable]*DrawableExt
	byNetCode  map[int]*DrawableExtData
}

func (c *clientDrawablesExt) init(cli *clientDrawables) {
	c.c = cli
	c.byDrawable = make(map[*Drawable]*DrawableExt)
	c.byNetCode = make(map[int]*DrawableExtData)
}

func (c *clientDrawablesExt) free() {
	c.byDrawable = nil
	c.byNetCode = nil
}

func (c *clientDrawablesExt) GetByNetCode(code int) *DrawableExtData {
	return c.byNetCode[code&0x7FFF]
}

func (c *clientDrawablesExt) SetByNetCode(code int) *DrawableExtData {
	netcode := code & 0x7FFF
	data := c.byNetCode[netcode]
	if data == nil {
		data = new(DrawableExtData)
		c.byNetCode[netcode] = data
		if dr := c.c.ByNetCode(uint16(code)); dr != nil {
			dr.SetExt().Data = data
		}
	}
	return data
}

func (c *clientDrawablesExt) Attach(dr *Drawable) {
	data := c.GetByNetCode(int(dr.NetCode32))
	if data == nil {
		return
	}
	ext := dr.SetExt()
	ext.Data = data
}

// Detach removes the association with a recycled drawable. A network object
// can still attach its cached label when it next becomes visible.
func (c *clientDrawablesExt) Detach(drawable *Drawable) {
	delete(c.byDrawable, drawable)
}

func (c *clientDrawablesExt) Delete(dr *Drawable) {
	delete(c.byNetCode, int(dr.NetCode32&0x7FFF))
}

func (s *Drawable) GetExt() *DrawableExt {
	if s == nil {
		return nil
	}
	return s.Client().Objs.Ext.byDrawable[s]
}

func (s *Drawable) SetExt() *DrawableExt {
	if s == nil {
		return nil
	}
	attachments := s.Client().Objs.Ext.byDrawable
	extension := attachments[s]
	if extension == nil {
		extension = new(DrawableExt)
		attachments[s] = extension
	}
	return extension
}

type DrawableExt struct {
	Data *DrawableExtData
}

type DrawableExtData struct {
	DisplayName      string
	DisplayNameColor color.Color
}
