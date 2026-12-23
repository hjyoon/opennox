package opennox

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestWestwoodFindPageMatchesOriginal448730(t *testing.T) {
	var original struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Mode, Help, Label, Action      string
			ListVisible, MessageVisible, Enabled bool
			Rooms                                []*string
		}
	}
	raw, err := os.ReadFile("testdata/westwood_find_page_original_448730.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &original))
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", original.GameExeSHA256)
	require.Len(t, original.Cases, 26)

	catalog := []byte(`{"entries":[
		{"id":"WolFind.wnd:Title","vals":[{"str":"WolFind.wnd:Title"}]},
		{"id":"WolFind.wnd:Loc","vals":[{"str":"WolFind.wnd:Loc"}]},
		{"id":"WolFind.wnd:GoFind","vals":[{"str":"WolFind.wnd:GoFind"}]},
		{"id":"WolFind.wnd:pageTitle","vals":[{"str":"WolFind.wnd:pageTitle"}]},
		{"id":"WolFind.wnd:Msg","vals":[{"str":"WolFind.wnd:Msg"}]},
		{"id":"WolFind.wnd:GoPage","vals":[{"str":"WolFind.wnd:GoPage"}]},
		{"id":"Woldlgs.c:FindSuccess","vals":[{"str":"findsuccess"}]},
		{"id":"Woldlgs.c:UserNotOn","vals":[{"str":"usernoton"}]},
		{"id":"Woldlgs.c:Paging","vals":[{"str":"paging:%s"}]},
		{"id":"Woldlgs.c:PageSuccess","vals":[{"str":"pagesuccess"}]},
		{"id":"Woldlgs.c:AlreadyInChannel","vals":[{"str":"alreadyinchannel"}]}
	]}`)
	catalogPath := filepath.Join(t.TempDir(), "strings.json")
	require.NoError(t, os.WriteFile(catalogPath, catalog, 0600))
	oldStrings := strMan
	t.Cleanup(func() { strMan = oldStrings })
	strMan = strman.New()
	require.NoError(t, strMan.ReadJSON(catalogPath))

	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 50, 50, 300, 250, nil)
	plain := func() *gui.Window {
		return g.NewWindowRaw(dialog, gui.StatusEnabled, 0, 0, 90, 20, nil)
	}
	list := gui.NewScrollListBoxRaw(g, dialog, gui.StatusEnabled, 20, 120, 260, 40,
		&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 4, LineHeight: 10})
	st := &westwoodLobbyScreen{channel: "#Lob_37_0", rooms: []xwis.Room{
		{ID: "#Lob_37_0", Name: "Brin"},
		{ID: "#Lob_37_1", Name: "Ix"},
	}}
	f := &westwoodFindPage{lobby: st, list: list, message: plain(), action: plain(), help: plain(), label: plain()}
	var help, label string
	f.help.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if ev, ok := ev.(*gui.StaticTextSetText); ok {
			help = ev.Text()
		}
		return nil
	})
	f.label.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if ev, ok := ev.(*gui.StaticTextSetText); ok {
			label = ev.Text()
		}
		return nil
	})

	check := func(name string) {
		t.Helper()
		for _, tc := range original.Cases {
			if tc.Name != name {
				continue
			}
			mode := "find"
			if f.mode == westwoodPageMode {
				mode = "page"
			}
			require.Equal(t, tc.Mode, mode, name)
			status := tc.Help
			switch tc.Name {
			case "find kept result":
				status = "findsuccess"
			case "find reply while page visible":
				status = "paging:Bob"
			}
			require.Equal(t, status, help, name)
			require.Equal(t, tc.Label, label, name)
			require.Equal(t, tc.Action, f.action.DrawData().Text(), name)
			require.Equal(t, tc.ListVisible, !f.list.GetFlags().IsHidden(), name)
			require.Equal(t, tc.MessageVisible, !f.message.GetFlags().IsHidden(), name)
			require.Equal(t, tc.Enabled, f.action.GetFlags().IsEnabled(), name)
			data := (*gui.ScrollListBoxData)(f.list.WidgetData)
			require.Equal(t, len(tc.Rooms), int(data.ItemCount), name)
			for i, row := range data.AllocatedRows()[:data.ItemCount] {
				want := " " // The original list widget inserts one space for a null string.
				if tc.Rooms[i] != nil {
					want = *tc.Rooms[i]
				}
				require.Equal(t, want, alloc.GoString16S(row.Text[:]), name)
			}
			return
		}
		t.Fatalf("missing original case %q", name)
	}

	f.showMode(westwoodFindMode)
	check("opened")
	start := time.Now()
	afterDelay := start.Add(westwoodFindPageDelay)
	queueReply := func(mode westwoodPeopleMode, result westwoodPeopleResult) {
		t.Helper()
		_, cancel := context.WithCancel(t.Context())
		t.Cleanup(cancel)
		replies := make(chan westwoodPeopleResult, 1)
		replies <- result
		f.requests[mode] = westwoodPeopleRequest{readyAt: afterDelay, result: replies, stop: cancel}
	}
	queueReply(westwoodFindMode, westwoodPeopleResult{room: "#Lob_37_1"})
	f.poll(start)
	check("find success")
	f.poll(afterDelay)
	check("find at ten seconds")
	f.poll(afterDelay.Add(time.Nanosecond))
	check("find after ten seconds")
	f.requests[westwoodFindMode] = westwoodPeopleRequest{}
	f.showMode(westwoodPageMode)
	check("page keeps result")
	f.showMode(westwoodFindMode)
	check("find kept result")

	queueReply(westwoodFindMode, westwoodPeopleResult{err: xwis.ErrChatUserUnavailable})
	f.poll(start)
	check("find reports user unavailable")
	require.Equal(t, "#Lob_37_1", f.found)

	queueReply(westwoodFindMode, westwoodPeopleResult{room: "#Lob_37_0"})
	f.poll(start)
	f.handleEvent_4489C0(dialog, &WindowListSelection{List: f.list, RowIndex: 0})
	check("choose current channel")
	queueReply(westwoodFindMode, westwoodPeopleResult{room: "#Other_0"})
	f.poll(start)
	check("find reports another game unavailable")
	queueReply(westwoodFindMode, westwoodPeopleResult{room: "#Lob_37_99"})
	f.poll(start)
	check("find result for missing directory row")
	require.Empty(t, f.found, "a blank result must not start a channel change")

	f.showMode(westwoodPageMode)
	f.setStatus(westwoodPageMode, "Woldlgs.c:Paging", "Bob")
	f.requests[westwoodPageMode].readyAt = afterDelay
	queueReply(westwoodFindMode, westwoodPeopleResult{room: "#Lob_37_1"})
	f.poll(start)
	check("find reply while page visible")
	queueReply(westwoodPageMode, westwoodPeopleResult{})
	f.poll(start)
	check("page success")
	f.poll(afterDelay.Add(time.Nanosecond))
	check("page after ten seconds")

	f.setStatus(westwoodPageMode, "Woldlgs.c:Paging", "Alice")
	f.showMode(westwoodFindMode)
	queueReply(westwoodPageMode, westwoodPeopleResult{})
	f.poll(start)
	require.Equal(t, "findsuccess", help, "a Page response must leave the Find status visible")
	f.showMode(westwoodPageMode)
	require.Equal(t, "pagesuccess", help, "show the stored response when the Page tab reopens")
}
