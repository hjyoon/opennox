//go:build !server

package opennox

import (
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestPlayQueuedMoviesUsesEverySlot_4B04C6(t *testing.T) {
	oldCount, oldPaths := queuedMovieCount_714A4C, queuedMoviePaths_714A58
	t.Cleanup(func() { queuedMovieCount_714A4C, queuedMoviePaths_714A58 = oldCount, oldPaths })
	queuedMovieCount_714A4C = 0
	queuedMoviePaths_714A58 = [2]string{"old-first.vqa", "old-second.vqa"}
	playQueuedMovies_4B04C6(func(path string) {
		t.Fatalf("empty queue played stale path %q", path)
	})
	queueMovieFile_4B0300("First.vqa")
	queueMovieFile_4B0300("Second.vqa")
	queueMovieFile_4B0300("Overflow.vqa")
	var paths []string
	var counts []int
	playQueuedMovies_4B04C6(func(path string) {
		paths = append(paths, path)
		counts = append(counts, queuedMovieCount_714A4C)
	})
	if !slices.Equal(paths, []string{"First.vqa", "Second.vqa"}) ||
		!slices.Equal(counts, []int{2, 1}) || queuedMovieCount_714A4C != 0 {
		t.Fatalf("played %v with live counts %v and final count %d", paths, counts, queuedMovieCount_714A4C)
	}
}

func TestDrawGeneralNoRenderingSkipsMovie(t *testing.T) {
	flags := noxflags.GetEngine()
	drawing := moviePlaybackActive_714A54
	stackCur := queuedMovieCount_714A4C
	hook := movieCompletionCallback_714A48
	escapeOnlyWord := memmap.PtrUint32(0x5D4594, movieEscapeOnlyOffset_714A50)
	previousEscapeOnly := *escapeOnlyWord
	t.Cleanup(func() {
		noxflags.ResetEngine()
		noxflags.SetEngine(flags)
		moviePlaybackActive_714A54 = drawing
		queuedMovieCount_714A4C = stackCur
		movieCompletionCallback_714A48 = hook
		*escapeOnlyWord = previousEscapeOnly
	})

	noxflags.SetEngine(noxflags.EngineNoRendering)
	movieCompletionCallback_714A48 = nil
	for _, escapeOnly := range []bool{false, true} {
		queuedMovieCount_714A4C = 1
		if err := (&Client{}).DrawGeneral(escapeOnly); err != nil {
			t.Fatal(err)
		}
		if moviePlaybackActive_714A54 || queuedMovieCount_714A4C != 0 {
			t.Fatal("movie state was not cleared in no-rendering mode")
		}
		if *escapeOnlyWord != uint32(bool2int(escapeOnly)) {
			t.Fatalf("Escape-only state = %d for input %t", *escapeOnlyWord, escapeOnly)
		}
	}
}

func TestDrawAndPresentNoRenderingSkipsInput(t *testing.T) {
	flags := noxflags.GetEngine()
	guiFlag := menuShellActive_69B5B0
	t.Cleanup(func() {
		noxflags.ResetEngine()
		noxflags.SetEngine(flags)
		menuShellActive_69B5B0 = guiFlag
	})

	noxflags.SetEngine(noxflags.EngineNoRendering | noxflags.EnginePause)
	menuShellActive_69B5B0 = 1
	(&Client{}).drawAndPresent()
	if noxflags.HasEngine(noxflags.EnginePause) {
		t.Fatal("GUI animation did not clear pause in no-rendering mode")
	}
}

func TestClientDrawNoRenderingAllowsNilInput(t *testing.T) {
	flags := noxflags.GetEngine()
	t.Cleanup(func() {
		noxflags.ResetEngine()
		noxflags.SetEngine(flags)
	})

	noxflags.SetEngine(noxflags.EngineNoRendering)
	if !(&Client{Client: &client.Client{}}).runClientFrame_435F80() {
		t.Fatal("headless draw stopped client update")
	}
}
