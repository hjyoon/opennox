package main

import (
	"debug/pe"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type goSourceVerification struct {
	MainAddresses         int
	LibraryAddresses      int
	MainNamedAddresses    int
	LibraryNamedAddresses int
	AddressOnlyCExports   int
	CExportOnlyAddresses  int
	AddressOnlyGoNames    int
	LegacyAliases         int
	DataAddresses         int
}

func verifyGoFunctionAddresses(root string, manifest *codeManifest, image *pe.File, starts map[uint64]struct{}) (*goSourceVerification, error) {
	base, _ := parseCodeAddress(manifest.ImageBase)
	// A registered address may have both a semantic Go name and a C ABI alias.
	mainAddresses, libraryAddresses := make(map[uint64]bool), make(map[uint64]bool)
	addressOnlyExports, addressOnlyGo := make(map[uint64]struct{}), make(map[uint64]struct{})
	aliases, data := make(map[uint64]struct{}), make(map[uint64]struct{})
	var missing []error
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == "testdata" || entry.Name() == ".git") {
			return filepath.SkipDir
		}
		if !entry.Type().IsRegular() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		positions := token.NewFileSet()
		file, err := parser.ParseFile(positions, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		addresses := mainAddresses
		if strings.HasPrefix(rel, "third_party/") {
			addresses = libraryAddresses
		}
		importsC := slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
			return spec.Path.Value == `"C"` || spec.Path.Value == "`C`"
		})
		for _, declaration := range file.Decls {
			for _, name := range goCallableNames(declaration) {
				for _, address := range goFunctionAddresses(name.Name) {
					if _, ok := starts[address]; ok {
						addressOnly := goAddressOnlyName.MatchString(name.Name)
						addresses[address] = addresses[address] || !addressOnly
						if !addressOnly {
							continue
						}
						if importsC && hasMatchingCExport(declaration, name.Name) {
							addressOnlyExports[address] = struct{}{}
						} else {
							addressOnlyGo[address] = struct{}{}
						}
						continue
					}
					if !fileBackedExecutableAddress(image, base, address) {
						continue
					}
					switch {
					case isExecutableDataAddress(manifest.Data, address):
						data[address] = struct{}{}
					case isLegacyGoAddressAlias(manifest.Functions, rel, name.Name, address):
						aliases[address] = struct{}{}
					default:
						missing = append(missing, fmt.Errorf("%s:%d: %s has unregistered executable address 0x%08X",
							rel, positions.Position(name.Pos()).Line, name.Name, address))
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read Go source: %w", err)
	}
	if len(missing) != 0 {
		return nil, errors.Join(missing...)
	}
	if len(mainAddresses)+len(libraryAddresses) == 0 {
		return nil, fmt.Errorf("no declarations with registered original code addresses in %s", root)
	}
	cExportOnlyAddresses := 0
	for address := range addressOnlyExports {
		if !mainAddresses[address] && !libraryAddresses[address] {
			cExportOnlyAddresses++
		}
	}
	return &goSourceVerification{
		MainAddresses:         len(mainAddresses),
		LibraryAddresses:      len(libraryAddresses),
		MainNamedAddresses:    countNamedGoAddresses(mainAddresses),
		LibraryNamedAddresses: countNamedGoAddresses(libraryAddresses),
		AddressOnlyCExports:   len(addressOnlyExports),
		CExportOnlyAddresses:  cExportOnlyAddresses,
		AddressOnlyGoNames:    len(addressOnlyGo),
		LegacyAliases:         len(aliases),
		DataAddresses:         len(data),
	}, nil
}

func countNamedGoAddresses(addresses map[uint64]bool) int {
	count := 0
	for _, named := range addresses {
		if named {
			count++
		}
	}
	return count
}

func hasMatchingCExport(declaration ast.Decl, symbol string) bool {
	function, ok := declaration.(*ast.FuncDecl)
	if !ok || function.Recv != nil || function.Doc == nil {
		return false
	}
	return slices.ContainsFunc(function.Doc.List, func(comment *ast.Comment) bool {
		fields := strings.Fields(comment.Text)
		return len(fields) == 2 && fields[0] == "//export" && fields[1] == symbol
	})
}

func goCallableNames(declaration ast.Decl) []*ast.Ident {
	if function, ok := declaration.(*ast.FuncDecl); ok {
		return []*ast.Ident{function.Name}
	}
	group, ok := declaration.(*ast.GenDecl)
	if !ok || group.Tok != token.VAR {
		return nil
	}
	var names []*ast.Ident
	for _, spec := range group.Specs {
		variable := spec.(*ast.ValueSpec)
		if _, ok := variable.Type.(*ast.FuncType); ok {
			names = append(names, variable.Names...)
			continue
		}
		for index, name := range variable.Names {
			if index >= len(variable.Values) {
				break
			}
			if _, ok := variable.Values[index].(*ast.FuncLit); ok {
				names = append(names, name)
			}
		}
	}
	return names
}

var goAddressToken = regexp.MustCompile(`^[0-9A-Fa-f]{6,8}$`)
var goJoinedAddressSuffix = regexp.MustCompile(`[A-Za-z]([0-9][0-9A-Fa-f]{5})$`)
var goAddressOnlyName = regexp.MustCompile(`(?i)^(?:(?:nox_)?xxx_)?(?:sub|fn|nullsub|fun|loc)_?[0-9a-f]{6,8}(?:_(?:go|[0-9]+))?$`)

// Some declarations carry several original addresses or put qualifiers after them.
// A name such as ObjectFromNetCode4ECCB0 can also end with an address directly.
func goFunctionAddresses(name string) []uint64 {
	parts := strings.Split(name, "_")
	var addresses []uint64
	for index, part := range parts {
		var digits string
		switch {
		case index > 0 && goAddressToken.MatchString(part):
			digits = part
		case index == len(parts)-1:
			if match := goJoinedAddressSuffix.FindStringSubmatch(part); match != nil {
				digits = match[1]
			}
		}
		if digits == "" {
			continue
		}
		address, _ := strconv.ParseUint(digits, 16, 32)
		if !slices.Contains(addresses, address) {
			addresses = append(addresses, address)
		}
	}
	return addresses
}

func fileBackedExecutableAddress(image *pe.File, base, address uint64) bool {
	for _, section := range image.Sections {
		start := base + uint64(section.VirtualAddress)
		if section.Characteristics&pe.IMAGE_SCN_MEM_EXECUTE != 0 && address >= start && address < start+uint64(section.Size) {
			return true
		}
	}
	return false
}

func isExecutableDataAddress(records []codeRecord, address uint64) bool {
	for _, record := range records {
		if !record.ExecutableSection {
			continue
		}
		start, _ := parseCodeAddress(record.Address)
		if address >= start && address < start+uint64(record.Size) {
			return true
		}
	}
	return false
}

func isLegacyGoAddressAlias(records []codeRecord, file, symbol string, address uint64) bool {
	// These published Go names retain historic addresses inside instructions.
	var original string
	switch {
	case file == "legacy/wall.go" && symbol == "nox_server_wallNextByY_4106B0":
		original = "FirstWallInRow_4106A0"
	case file == "legacy/gui_escape_menu_native.go" && symbol == "nox_xxx_quitMenuCanAutoSave_445830":
		original = "LoadEscapeMenu_445790"
	default:
		return false
	}
	for _, record := range records {
		start, _ := parseCodeAddress(record.Address)
		if record.Name == original && address > start && address < start+uint64(record.Size) {
			return true
		}
	}
	return false
}
