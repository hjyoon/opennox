package opennox

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	client.RegisterDraw("MaidenDraw", legacy.Get_nox_thing_maiden_draw(), client.DrawDataMonster, parseMaidenDraw_44BD60)
}

// parseMaidenDraw_44BD60 uses the MonsterDraw layout. GAME.EXE at PE32 file
// offset 0x04BD60 installs the MaidenDraw callback after the parser returns.
func parseMaidenDraw_44BD60(objectType *client.ObjectType, file *binfile.MemFile, typeName string, parseBuffer []byte) error {
	err := parseMonsterDraw_44BB80(objectType, file, typeName, parseBuffer)
	objectType.DrawFunc = legacy.Get_nox_thing_maiden_draw()
	return err
}
