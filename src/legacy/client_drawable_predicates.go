package legacy

import "github.com/opennox/opennox/v1/client"

func Sub_459DB0(drawable *client.Drawable) int {
	return bool2int(drawable != nil && drawable.ObjClass&0x400000 != 0 && drawable.ObjSubClass&8 != 0)
}
