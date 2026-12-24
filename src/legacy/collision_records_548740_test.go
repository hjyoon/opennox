package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func initCollisionRecordsFixture(t *testing.T) {
	t.Helper()
	previous := abiCollisionHits548630
	buckets := memmap.PtrT[[256]uint32](0x5D4594, collisionBucketsOffset_83462C)
	previousBuckets, previousHead := *buckets, legacyWords.collisionRecordHeadPE32_834A2C
	abiCollisionHits548630 = server.CollisionHits548630{}
	Nox_xxx_allocHitArray_5486D0()
	t.Cleanup(func() {
		abiCollisionHits548630 = previous
		*buckets, legacyWords.collisionRecordHeadPE32_834A2C = previousBuckets, previousHead
	})
}
