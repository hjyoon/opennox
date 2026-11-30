package legacy

import "github.com/opennox/opennox/v1/server"

var minimapMonsterIterator50AAE0 server.MinimapMonsterIterator50AAE0

var minimapMonsterFirstImpl50AAE0 = func() *server.Object {
	return minimapMonsterIterator50AAE0.First(GetServer().S().Objs.First())
}

var minimapMonsterNextImpl50AB10 = func() *server.Object {
	return minimapMonsterIterator50AAE0.Next()
}
