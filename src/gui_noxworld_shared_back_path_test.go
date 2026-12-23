package opennox

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// The unchanged shared MainBG Escape handler and C noxworld controller both
// enter backFromServerBrowser_4373A0. A live native owner uses its cleanup before the
// original Back function can dereference the unused legacy window globals.
// This is source-wiring coverage; real-key headless checks verify the route.
func TestNoxWorldSharedBackEntryPath(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "gui_noxworld.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var entry, closeBrowser, cleanupBrowser *ast.FuncDecl
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok {
			switch function.Name.Name {
			case "backFromServerBrowser_4373A0":
				entry = function
			case "closeNoxWorldToPreviousMenu":
				closeBrowser = function
			case "closeNoxWorldMenu":
				cleanupBrowser = function
			}
		}
	}
	if entry == nil || entry.Body == nil || len(entry.Body.List) < 2 {
		t.Fatal("missing original Nox World Back body")
	}
	compact := func(node ast.Node) string {
		if node == nil {
			return ""
		}
		var output bytes.Buffer
		if err := format.Node(&output, fset, node); err != nil {
			t.Fatal(err)
		}
		return strings.Join(strings.Fields(output.String()), "")
	}
	first, ok := entry.Body.List[0].(*ast.IfStmt)
	t.Run("native owner precedes legacy globals", func(t *testing.T) {
		if !ok || compact(first.Cond) != "noxWorldNative!=nil" {
			t.Error("shared Escape can enter the unused legacy controller while the native browser is live")
		}
	})
	t.Run("native list Back", func(t *testing.T) {
		if !ok || len(first.Body.List) < 1 || compact(first.Body.List[0]) != "noxWorldNative.backFromList_4373A0()" {
			t.Error("shared Back bypasses the native browser's host and slide-out handling")
		}
	})
	t.Run("native Back keeps the loading label hidden", func(t *testing.T) {
		if closeBrowser == nil || cleanupBrowser == nil || !strings.Contains(compact(closeBrowser.Body), "closeNoxWorldMenu()") {
			t.Fatal("missing native browser teardown")
		}
		var calls []string
		ast.Inspect(cleanupBrowser.Body, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok && compact(call.Fun) == "setMainMenuLoadingTextHidden_4A24C0" {
				calls = append(calls, compact(call))
			}
			return true
		})
		if len(calls) != 1 || calls[0] != "setMainMenuLoadingTextHidden_4A24C0(true)" {
			t.Fatalf("browser teardown must hide MainBG's loading label, got %v", calls)
		}
	})
	t.Run("native owner return", func(t *testing.T) {
		if !ok || len(first.Body.List) < 2 || compact(first.Body.List[1]) != "return" {
			t.Error("shared Back can continue into unused legacy window globals")
		}
	})
	t.Run("no extra native services", func(t *testing.T) {
		if !ok || first.Init != nil || first.Else != nil || len(first.Body.List) != 2 {
			t.Error("native Back adds services or changes the nil-owner branch")
		}
	})
	t.Run("legacy context remains after native return", func(t *testing.T) {
		if compact(entry.Body.List[1]) != "c:=noxClient" {
			t.Error("native cleanup is not before the unchanged legacy Back context")
		}
	})
	t.Run("legacy info and create branches retained", func(t *testing.T) {
		body := compact(entry.Body)
		for _, original := range []string{
			"legacy.LobbyServerInfoWindow_69B52C()",
			"legacy.LobbyHostSelectionActive_69B55C()==1",
			"legacy.SetLobbyMapMarkersEnabled_4375C0(1)",
			"c.returnToPreviousMenu_43C1E0()",
		} {
			if !strings.Contains(body, original) {
				t.Errorf("original legacy Back branch lost: %s", original)
			}
		}
	})
}
