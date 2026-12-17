package server

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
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

func TestDetailedPathDiagnosticsWriteOriginalBuffer(t *testing.T) {
	buffer := waypointPathDebugBuffer(t)
	sentinel := bytes.Repeat([]byte{'x'}, len(buffer))
	copy(buffer, sentinel)

	paths := new(serverAIPaths)
	paths.workingPathPoints_81AE94 = []types.Pointf{{X: 1}, {X: 2}, {X: 3}}
	paths.workingPointCount_81AE98 = len(paths.workingPathPoints_81AE94)
	var output [3]types.Pointf

	noxflags.UnsetEngine(noxflags.EngineShowAI)
	paths.CopyDetailedSearchPath(output[:])
	if !bytes.Equal(buffer, sentinel) {
		t.Fatalf("disabled diagnostic buffer = %q, want unchanged bytes", buffer)
	}

	noxflags.SetEngine(noxflags.EngineShowAI)
	assertMessage := func(message string) {
		t.Helper()
		want := bytes.Clone(sentinel)
		copy(want, message)
		want[len(message)] = 0
		if !bytes.Equal(buffer, want) {
			t.Fatalf("diagnostic buffer = %q, want %q", buffer, want)
		}
	}
	paths.CopyDetailedSearchPath(output[:])
	assertMessage("appendWorkPath: Path truncated.\n")

	paths.s = new(Server)
	paths.s.SetFrame(0xfffffff0)
	paths.s.Types.byInd = []*ObjectType{nil, {id: "Wolf"}}
	paths.ReportDetailedSearchFailure_50BA00(&Object{TypeInd: 1, NetCode: 0x80000023}, "Exhausted search space")
	assertMessage("-16: Wolf(#-2147483613), buildPath: Exhausted search space\n")
}
