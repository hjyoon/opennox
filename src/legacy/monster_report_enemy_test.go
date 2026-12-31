package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func TestNotifyMonsterEnemySighted533030(t *testing.T) {
	for _, id := range []int{-1, 0, 301} {
		update := new(server.MonsterUpdateData)
		monster := &server.Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(update)}
		target := new(server.Object)
		if id >= 0 {
			set := new([21]uint32)
			set[17] = uint32(id)
			update.SoundSet = unsafe.Pointer(set)
		}
		played := false
		got := notifyMonsterEnemySighted_533030(monster, target, func(value sound.ID, source server.Obj, kind int, code uint32) {
			if played || int(value) != id || source != monster || kind != 0 || code != 0 {
				t.Fatal("unexpected recognition sound")
			}
			played = true
			monster.UpdateData = unsafe.Pointer(new(server.MonsterUpdateData))
		}, func(cb *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) unsafe.Pointer {
			if played != (id >= 0) || cb != &update.ScriptEnemySighted || caller != target || trigger != monster || event != 12 {
				t.Fatal("incorrect script callback or order")
			}
			return unsafe.Pointer(target)
		})
		if got != unsafe.Pointer(target) {
			t.Fatal("lost script result")
		}
	}
}
