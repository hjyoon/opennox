package opennox

import (
	"fmt"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type clientMapObjectSaveServices_51DED0 struct {
	firstDrawable         func() *client.Drawable
	typeNeedsServerObject func(typeIndex int) bool
	typeHasMapIcon        func(typeIndex int) bool
	typeName              func(typeIndex int) string
	newObject             func(typeName string) *server.Object
	saveObject            func(object *server.Object) int
	freeObject            func(object *server.Object)
}

// writeClientOnlyMapObjectRecords_51DED0 writes eligible client drawables
// through temporary server objects in link order. GAME.EXE PE32 file offset
// 0x11DED0.
func writeClientOnlyMapObjectRecords_51DED0(services clientMapObjectSaveServices_51DED0) error {
	if services.firstDrawable == nil || services.typeNeedsServerObject == nil || services.typeHasMapIcon == nil ||
		services.typeName == nil || services.newObject == nil || services.saveObject == nil || services.freeObject == nil {
		return fmt.Errorf("incomplete client-object save hooks")
	}
	for drawable := services.firstDrawable(); drawable != nil; drawable = drawable.NextDrawable {
		typeIndex := int(drawable.TypeIDVal)
		if services.typeNeedsServerObject(typeIndex) || !services.typeHasMapIcon(typeIndex) {
			continue
		}
		typeName := services.typeName(typeIndex)
		if typeName == "" {
			return fmt.Errorf("client drawable type %d has no name", typeIndex)
		}
		temporaryObject := services.newObject(typeName)
		if temporaryObject == nil {
			return fmt.Errorf("cannot allocate temporary %q object", typeName)
		}
		allocatorNetCode := temporaryObject.NetCode
		temporaryObject.WorldPosition.X = legacy.CenterDrawableMapCoordinate_51DF2C(int32(drawable.WorldPosition.X))
		temporaryObject.WorldPosition.Y = legacy.CenterDrawableMapCoordinate_51DF2C(int32(drawable.WorldPosition.Y))
		temporaryObject.Extent = drawable.NetCode32
		temporaryObject.ScriptIDVal = int32(drawable.NetCode32)
		temporaryObject.NetCode = drawable.NetCode32
		temporaryObject.ObjFlags = drawable.ObjFlags
		temporaryObject.XStatusFlags = drawable.XStatusFlags
		services.saveObject(temporaryObject) // GAME.EXE 0051DF59 discards the result.
		temporaryObject.NetCode = allocatorNetCode
		services.freeObject(temporaryObject)
	}
	return nil
}

func mapSaveClient(world *server.Server) *Client {
	if noxClient != nil && noxClient.Client != nil && noxClient.Server == world {
		return noxClient
	}
	return nil
}

func (local *Client) saveClientOnlyMapObjects_51DED0(mapFile *cryptfile.CryptFile) error {
	world := local.Server
	return writeClientOnlyMapObjectRecords_51DED0(clientMapObjectSaveServices_51DED0{
		firstDrawable: local.Objs.FirstDrawable_45A060,
		typeNeedsServerObject: func(typeIndex int) bool {
			return objectTypeNeedsServerInstance_4E3AD0(world, typeIndex) != 0
		},
		typeHasMapIcon: func(typeIndex int) bool {
			return objectTypeHasIcon_4E3B80(world, typeIndex)
		},
		typeName: func(typeIndex int) string {
			objectType := local.Things.TypeByInd(typeIndex)
			if objectType == nil {
				return ""
			}
			return objectType.ID()
		},
		newObject: world.NewObjectByTypeID,
		saveObject: func(object *server.Object) int {
			return writeMapObjectAndInventory_51DF90(mapFile, object)
		},
		freeObject: func(object *server.Object) {
			world.Objs.FreeObject(object)
		},
	})
}
