package opennox

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// The graphical host awards the normal multiplayer spells without god mode.
func TestGraphicalHostUsesMultiplayerSpellPermissions(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "game.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var body *ast.BlockStmt
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "startServer" {
			body = fn.Body
		}
	}
	if body == nil {
		t.Fatal("server entry missing")
	}
	var admin, god, boundary token.Pos
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if fn, ok := call.Fun.(*ast.Ident); ok && fn.Name == "nox_xxx_parseGamedataBinPre_4D1630" {
			boundary = call.Pos()
		}
		fn, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if fn.Sel.Name == "nox_xxx_parseGamedataBinPre_4D1630" {
			boundary = call.Pos()
		}
		pkg, ok := fn.X.(*ast.Ident)
		if !ok || pkg.Name != "noxflags" || len(call.Args) != 1 {
			return true
		}
		flag, ok := call.Args[0].(*ast.SelectorExpr)
		if !ok {
			return true
		}
		flagPkg, ok := flag.X.(*ast.Ident)
		if !ok || flagPkg.Name != "noxflags" {
			return true
		}
		if fn.Sel.Name == "SetEngine" && flag.Sel.Name == "EngineAdmin" {
			admin = call.Pos()
		}
		if fn.Sel.Name == "UnsetEngine" && flag.Sel.Name == "EngineGodMode" {
			god = call.Pos()
		}
		return true
	})
	if admin == token.NoPos || god == token.NoPos {
		t.Fatal("server entry must enable ordinary multiplayer spell permissions and clear god mode")
	}
	if boundary == token.NoPos || admin >= boundary || god >= boundary {
		t.Fatal("multiplayer permissions must precede player initialization")
	}
}
