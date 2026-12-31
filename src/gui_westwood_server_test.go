package opennox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/opennox/xwis"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestWestwoodDirectoryRequest41D530(t *testing.T) {
	start := time.Now()
	ready := make(chan time.Time, 1)
	cancel, result := requestWestwoodServerList(func(ctx context.Context) ([]xwis.LobbyServer, error) {
		deadline, _ := ctx.Deadline()
		ready <- deadline
		<-ctx.Done()
		return nil, ctx.Err()
	})
	defer cancel()
	deadline := <-ready
	require.False(t, deadline.Before(start.Add(30*time.Second)))
	require.False(t, deadline.After(time.Now().Add(30*time.Second)))
	cancel()
	select {
	case reply := <-result:
		require.ErrorIs(t, reply.err, context.Canceled)
		require.Empty(t, reply.servers)
	case <-time.After(time.Second):
		t.Fatal("directory request kept waiting after cancellation")
	}
}

func TestWestwoodServerPickerMatchesOriginal449530(t *testing.T) {
	if isDedicatedServer {
		t.Skip("requires the client window loader")
	}
	var original struct {
		GameExeSHA256 string
		Cases         []struct {
			Name          string
			Rows          []string
			Position      [2]int
			Focus         uint
			Selected      int
			Enabled, Open bool
		}
	}
	raw, err := os.ReadFile("testdata/westwood_server_picker_original_449530.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &original))
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", original.GameExeSHA256)
	require.Len(t, original.Cases, 8)

	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("window", 0700))
	require.NoError(t, os.WriteFile("window/servlist.wnd", []byte(`
WINDOW
  1960 190 140 250 210 USER;
  STATUS = ENABLED+ABOVE;
  CHILD
    WINDOW
      1961 15 45 210 130 SCROLLLISTBOX;
      STATUS = ENABLED;
      DATA = 16 10 0 1 0 0 0;
    END
    WINDOW
      1962 15 180 58 20 PUSHBUTTON;
      STATUS = ENABLED;
    END
    WINDOW
      1963 163 180 58 20 PUSHBUTTON;
      STATUS = ENABLED;
    END
  END
END
`), 0600))
	oldClient := noxClient
	t.Cleanup(func() { noxClient = oldClient })
	log := slog.Default()
	srv := server.New(log, nil, strMan)
	t.Cleanup(srv.Close)

	for _, tc := range original.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			renderer := noxrender.NewRender(log, nil)
			g := gui.New(renderer)
			t.Cleanup(g.DestroyAll)
			noxClient = &Client{Client: &client.Client{GUI: g, Server: srv, Log: log}, r: NewNoxRender(renderer)}
			var view *westwoodServerList
			var chosen xwis.LobbyServer
			var canceled bool
			view = newWestwoodServerList_449530(func() {
				canceled = true
				closeWestwoodModal(view.window)
			}, func(s xwis.LobbyServer) {
				chosen = s
				closeWestwoodModal(view.window)
			})
			require.NotNil(t, view)

			var servers []xwis.LobbyServer
			if len(tc.Rows) != 0 {
				servers = []xwis.LobbyServer{
					{Addr: "127.0.0.1:4110", Name: "Local Test"},
					{Addr: xwis.DefaultAddress, Name: "XWIS"},
				}
			}
			view.fill(servers)
			require.Equal(t, image.Pt(tc.Position[0], tc.Position[1]), view.window.Offs())
			require.Equal(t, tc.Focus, g.Focused().ID())
			data := (*gui.ScrollListBoxData)(view.list.WidgetData)
			require.Equal(t, len(tc.Rows), int(data.ItemCount))
			rows := data.AllocatedRows()[:data.ItemCount]
			for i, row := range rows {
				require.Equal(t, tc.Rows[i], alloc.GoString16S(row.Text[:]))
			}
			click := func(index int) {
				t.Helper()
				top := uint32(0)
				if index > 0 {
					top = rows[index-1].ContentBottom
				}
				y := int((top+rows[index].ContentBottom)/2) - int(data.ScrollOffset)
				pos := view.list.GlobalPos().Add(image.Pt(8, y))
				view.list.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: pos})
			}
			activate := func(id uint) {
				view.window.DispatchWindowMessage(&WindowControlActivated{Control: view.window.ChildByID(id)})
			}
			switch tc.Name {
			case "select second server", "choose second from lobby":
				click(1)
			case "click selected server again":
				click(0)
				activate(1962)
				require.Empty(t, chosen.Addr, "deselection must prevent connecting")
			}

			require.Equal(t, tc.Selected, gui.ScrollListBoxSelection(view.list))
			require.Equal(t, tc.Enabled, view.ok.GetFlags().IsEnabled())
			switch tc.Name {
			case "choose second from lobby":
				activate(1962)
				require.Equal(t, servers[1], chosen)
			case "cancel from login", "cancel from lobby":
				activate(1963)
				require.True(t, canceled)
				require.Empty(t, chosen.Addr)
			}
			require.Equal(t, tc.Open, g.StackHead() == view.window)
		})
	}
}

func TestWestwoodServerSwitchErrorMatchesOriginal41E1B0(t *testing.T) {
	var original struct {
		GameExeSHA256 string
		Cases         []struct {
			Name    string
			Status  string
			Actions [][]any
		}
	}
	raw, err := os.ReadFile("testdata/westwood_server_switch_original_41e1b0.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &original))
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", original.GameExeSHA256)
	failures := map[string][]error{
		"0x80040064": {xwis.ErrNicknameInUse},
		"0x80040065": {xwis.ErrLoginRejected},
		"0x80040067": {&net.OpError{Op: "dial", Net: "tcp", Err: syscall.ENETDOWN}},
		"0x80040068": {&net.DNSError{IsNotFound: true}},
		"0x80040069": {errors.New("relay disconnected")},
		"0x8004006a": {context.DeadlineExceeded, &net.DNSError{IsTimeout: true}},
	}
	checked := 0
	for _, tc := range original.Cases {
		if tc.Status == "" {
			continue
		}
		t.Run(tc.Name, func(t *testing.T) {
			require.NotEmpty(t, failures[tc.Status])
			for _, action := range tc.Actions {
				if action[0] == "show dialog" {
					for _, err := range failures[tc.Status] {
						got := westwoodLoginErrorID(fmt.Errorf("switch server: %w", err))
						require.True(t, strings.EqualFold("Wol.c:"+action[3].(string), string(got)), "%v: %s", err, got)
					}
					return
				}
			}
			t.Fatal("original error dialog missing from the trace")
		})
		checked++
	}
	require.Equal(t, len(failures), checked)
}
