package server

import (
	"testing"

	"github.com/opennox/libs/types"
)

func TestAIPathMaybeAppendWorkPath50B9A0PreservesStatusGate(t *testing.T) {
	paths := new(serverAIPaths)
	paths.workingPathPoints_81AE94 = []types.Pointf{{X: 1}, {X: 2}, {X: 3}, {X: 4}}
	paths.workingPointCount_81AE98 = len(paths.workingPathPoints_81AE94)

	out := make([]types.Pointf, 3)
	if got := paths.CopyDetailedSearchPath(out); got != 2 {
		t.Fatalf("truncated point count = %d, want 2", got)
	}
	if paths.DetailedSearchResult_75AE74 != 1 {
		t.Fatalf("successful oversized path status = %d, want 1", paths.DetailedSearchResult_75AE74)
	}
	if out[0] != paths.workingPathPoints_81AE94[0] || out[1] != paths.workingPathPoints_81AE94[1] || out[2] != (types.Pointf{}) {
		t.Fatalf("truncated path = %v, want first two points and reserved final slot", out)
	}

	paths.DetailedSearchResult_75AE74 = 2
	clear(out)
	if got := paths.CopyDetailedSearchPath(out); got != 2 {
		t.Fatalf("failed oversized point count = %d, want 2", got)
	}
	if paths.DetailedSearchResult_75AE74 != 2 {
		t.Fatalf("failed path status was overwritten: got %d, want 2", paths.DetailedSearchResult_75AE74)
	}

	paths.DetailedSearchResult_75AE74 = 0
	paths.workingPointCount_81AE98 = len(out)
	clear(out)
	if got := paths.CopyDetailedSearchPath(out); got != 2 {
		t.Fatalf("fitting point count = %d, want 2", got)
	}
	if paths.DetailedSearchResult_75AE74 != 0 {
		t.Fatalf("fitting path status = %d, want 0", paths.DetailedSearchResult_75AE74)
	}
}
