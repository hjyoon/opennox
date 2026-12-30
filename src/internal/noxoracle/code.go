package main

import (
	"crypto/sha256"
	"debug/pe"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const codeManifestSchema = "opennox-game-exe-code-v2"

type codeRecord struct {
	Name                        string                      `json:"name"`
	Address                     string                      `json:"address"`
	Size                        uint32                      `json:"size"`
	SHA256                      string                      `json:"sha256"`
	Purpose                     string                      `json:"purpose"`
	Evidence                    []codeRangeEvidence         `json:"evidence,omitempty"`
	DirectCallSite              string                      `json:"direct_call_site,omitempty"`
	TailJumpSite                string                      `json:"tail_jump_site,omitempty"`
	WindowCallbackRegistration  *windowCallbackRegistration `json:"window_callback_registration,omitempty"`
	ExecutableSection           bool                        `json:"executable_section,omitempty"`
	CallbackTableStride         uint32                      `json:"callback_table_stride,omitempty"`
	CallbackTableOffsets        []uint32                    `json:"callback_table_offsets,omitempty"`
	CallbackTableIndexed        bool                        `json:"callback_table_indexed,omitempty"`
	CallbackTableNameTerminated bool                        `json:"callback_table_name_terminated,omitempty"`
}

type codeRangeEvidence struct {
	Name    string `json:"name"`
	Purpose string `json:"purpose"`
}

type windowCallbackRegistration struct {
	PushSite string `json:"push_site"`
	CallSite string `json:"call_site"`
}

type jumpContinuation struct {
	Name    string   `json:"name"`
	Address string   `json:"address"`
	Sites   []string `json:"sites"`
	Purpose string   `json:"purpose"`
}

type codeManifest struct {
	Schema                 string             `json:"schema"`
	OracleID               string             `json:"oracle_id"`
	Path                   string             `json:"path"`
	FileSHA256             string             `json:"file_sha256"`
	Format                 string             `json:"format"`
	ImageBase              string             `json:"image_base"`
	AllowOverlappingRanges bool               `json:"allow_overlapping_ranges,omitempty"`
	Functions              []codeRecord       `json:"functions"`
	Data                   []codeRecord       `json:"data,omitempty"`
	JumpContinuations      []jumpContinuation `json:"jump_continuations,omitempty"`
}

type codeVerification struct {
	OracleID              string
	CodeRanges            int
	DataRanges            int
	DirectCallEntries     int
	TailJumpEntries       int
	JumpContinuations     int
	CallbackTables        int
	CallbackEntries       int
	WindowCallbackEntries int
	GoSource              *goSourceVerification
}

func verifyCodeOracle(root, manifestPath, oracleManifestPath, goSource string) (*codeVerification, error) {
	m, err := readCodeManifest(manifestPath)
	if err != nil {
		return nil, err
	}
	oracle, err := readManifest(oracleManifestPath)
	if err != nil {
		return nil, fmt.Errorf("read full-tree oracle manifest: %w", err)
	}
	if oracle.ID != m.OracleID {
		return nil, fmt.Errorf("code oracle id %q does not match full-tree oracle id %q", m.OracleID, oracle.ID)
	}
	fileBound := false
	for _, rec := range oracle.Files {
		if rec.Path == m.Path {
			fileBound = rec.SHA256 == m.FileSHA256
			break
		}
	}
	if !fileBound {
		return nil, fmt.Errorf("%s code oracle is not bound to the same file in full-tree oracle %q", m.Path, oracle.ID)
	}
	name := filepath.Join(root, filepath.FromSlash(m.Path))
	info, err := os.Lstat(name)
	if err != nil {
		return nil, fmt.Errorf("inspect %s: %w", m.Path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a real regular file", m.Path)
	}
	digest, _, err := hashFile(name)
	if err != nil {
		return nil, fmt.Errorf("hash %s: %w", m.Path, err)
	}
	if digest != m.FileSHA256 {
		return nil, fmt.Errorf("%s SHA-256 mismatch: got %s, want %s", m.Path, digest, m.FileSHA256)
	}

	f, err := pe.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open %s as PE: %w", m.Path, err)
	}
	defer f.Close()
	if f.Machine != pe.IMAGE_FILE_MACHINE_I386 {
		return nil, fmt.Errorf("%s machine is %#x, want I386 (%#x)", m.Path, f.Machine, pe.IMAGE_FILE_MACHINE_I386)
	}
	oh, ok := f.OptionalHeader.(*pe.OptionalHeader32)
	if !ok || oh.Magic != 0x10b {
		return nil, fmt.Errorf("%s is not PE32", m.Path)
	}
	base, _ := parseCodeAddress(m.ImageBase)
	if uint64(oh.ImageBase) != base {
		return nil, fmt.Errorf("%s image base is %#x, want %s", m.Path, oh.ImageBase, m.ImageBase)
	}

	functionStarts := make(map[uint64]struct{}, len(m.Functions))
	directCallStarts := make(map[uint64]struct{})
	tailJumpStarts := make(map[uint64]struct{})
	windowCallbackStarts := make(map[uint64]struct{})
	for _, rec := range m.Functions {
		va, _ := parseCodeAddress(rec.Address)
		data, section, err := readCodeRange(f, va, rec.Size)
		if err != nil {
			return nil, fmt.Errorf("%s at %s: %w", rec.Name, rec.Address, err)
		}
		got := sha256.Sum256(data)
		if hex.EncodeToString(got[:]) != rec.SHA256 {
			return nil, fmt.Errorf("%s at %s in %s has SHA-256 %x, want %s", rec.Name, rec.Address, section, got, rec.SHA256)
		}
		if rec.DirectCallSite != "" {
			site, _ := parseCodeAddress(rec.DirectCallSite)
			if err := verifyDirectBranch(f, site, va, 0xe8, "CALL"); err != nil {
				return nil, fmt.Errorf("%s at %s, call site %s: %w", rec.Name, rec.Address, rec.DirectCallSite, err)
			}
			directCallStarts[va] = struct{}{}
		}
		if rec.TailJumpSite != "" {
			site, _ := parseCodeAddress(rec.TailJumpSite)
			if err := verifyDirectBranch(f, site, va, 0xe9, "JMP"); err != nil {
				return nil, fmt.Errorf("%s at %s, tail jump site %s: %w", rec.Name, rec.Address, rec.TailJumpSite, err)
			}
			tailJumpStarts[va] = struct{}{}
		}
		if registration := rec.WindowCallbackRegistration; registration != nil {
			push, _ := parseCodeAddress(registration.PushSite)
			call, _ := parseCodeAddress(registration.CallSite)
			if err := verifyWindowCallbackRegistration(f, push, call, va); err != nil {
				return nil, fmt.Errorf("%s at %s, window registration at %s: %w", rec.Name, rec.Address, registration.CallSite, err)
			}
			windowCallbackStarts[va] = struct{}{}
		}
		functionStarts[va] = struct{}{}
	}
	callbackStarts := make(map[uint64]struct{})
	callbackTables := 0
	for _, rec := range m.Data {
		va, _ := parseCodeAddress(rec.Address)
		// Some original jump tables are data embedded in .text. Require an
		// explicit per-record section classification; default data still
		// requires a non-executable section. Every byte remains SHA-bound.
		data, section, err := readPERange(f, va, rec.Size, rec.ExecutableSection)
		if err != nil {
			return nil, fmt.Errorf("%s at %s: %w", rec.Name, rec.Address, err)
		}
		got := sha256.Sum256(data)
		if hex.EncodeToString(got[:]) != rec.SHA256 {
			return nil, fmt.Errorf("%s at %s in %s has SHA-256 %x, want %s", rec.Name, rec.Address, section, got, rec.SHA256)
		}
		if rec.CallbackTableStride != 0 {
			if err := verifyCallbackTable(f, data, rec, functionStarts, callbackStarts); err != nil {
				return nil, fmt.Errorf("%s at %s: %w", rec.Name, rec.Address, err)
			}
			callbackTables++
		}
	}
	for _, continuation := range m.JumpContinuations {
		target, _ := parseCodeAddress(continuation.Address)
		for _, value := range continuation.Sites {
			site, _ := parseCodeAddress(value)
			if err := verifyContinuationJump(f, site, target); err != nil {
				return nil, fmt.Errorf("%s at %s, jump site %s: %w", continuation.Name, continuation.Address, value, err)
			}
		}
		functionStarts[target] = struct{}{}
	}
	var source *goSourceVerification
	if goSource != "" {
		source, err = verifyGoFunctionAddresses(goSource, m, f, functionStarts)
		if err != nil {
			return nil, err
		}
	}
	return &codeVerification{
		OracleID:              m.OracleID,
		CodeRanges:            len(m.Functions),
		DataRanges:            len(m.Data),
		DirectCallEntries:     len(directCallStarts),
		TailJumpEntries:       len(tailJumpStarts),
		JumpContinuations:     len(m.JumpContinuations),
		CallbackTables:        callbackTables,
		CallbackEntries:       len(callbackStarts),
		WindowCallbackEntries: len(windowCallbackStarts),
		GoSource:              source,
	}, nil
}

// verifyDirectBranch confirms the declared PE32 rel32 instruction and target.
func verifyDirectBranch(f *pe.File, site, entry uint64, opcode byte, mnemonic string) error {
	target, err := readDirectBranchTarget(f, site, opcode, mnemonic)
	if err != nil {
		return err
	}
	if target != entry {
		return fmt.Errorf("direct %s targets 0x%08X, want 0x%08X", mnemonic, target, entry)
	}
	return nil
}

func readDirectBranchTarget(f *pe.File, site uint64, opcode byte, mnemonic string) (uint64, error) {
	const instructionSize = 5
	code, _, err := readCodeRange(f, site, instructionSize)
	if err != nil {
		return 0, err
	}
	if code[0] != opcode {
		return 0, fmt.Errorf("expected a direct %s rel32 opcode", mnemonic)
	}
	next := uint32(site) + instructionSize
	target := next + binary.LittleEndian.Uint32(code[1:])
	if target == next {
		return 0, fmt.Errorf("direct %s targets its following instruction", mnemonic)
	}
	return uint64(target), nil
}

func verifyContinuationJump(f *pe.File, site, target uint64) error {
	code, _, err := readCodeRange(f, site, 2)
	if err != nil {
		return err
	}
	if code[0] != 0xeb {
		return verifyDirectBranch(f, site, target, 0xe9, "JMP")
	}
	next := uint32(site) + 2
	if code[1] == 0 {
		return errors.New("direct JMP targets its following instruction")
	}
	if destination := uint64(next + uint32(int32(int8(code[1])))); destination != target {
		return fmt.Errorf("short JMP targets 0x%08X, want 0x%08X", destination, target)
	}
	return nil
}

func verifyWindowCallbackRegistration(f *pe.File, push, call, entry uint64) error {
	if call <= push || call-push < 6 {
		return errors.New("invalid window callback argument span")
	}
	setter, err := readDirectBranchTarget(f, call, 0xe8, "CALL")
	if err != nil {
		return err
	}
	var firstSlot, lastSlot int
	switch setter {
	case 0x0046B070, 0x0046B2C0, 0x0046B300, 0x0046B340, 0x004A0AD0:
		firstSlot, lastSlot = 1, 1
	case 0x0046B430:
		firstSlot, lastSlot = 1, 3
	case 0x004601F0:
		firstSlot, lastSlot = 5, 6
	default:
		return fmt.Errorf("CALL to 0x%08X is outside the original window callback setters and loaders", setter)
	}
	// Each supported PUSH occupies at most five bytes. The window factories
	// can also store the window pointer in a global before calling the setter.
	if call-push > uint64(lastSlot+2)*5 {
		return errors.New("invalid window callback argument span")
	}
	args, _, err := readCodeRange(f, push, uint32(call-push))
	if err != nil {
		return err
	}
	if args[0] != 0x68 {
		return errors.New("expected a PUSH imm32 operand for the window callback")
	}
	if target := uint64(binary.LittleEndian.Uint32(args[1:5])); target != entry {
		return fmt.Errorf("window callback PUSH targets 0x%08X, want 0x%08X", target, entry)
	}
	// In cdecl, the pushes after the callback determine its zero-based
	// argument position.
	slot := 0
	for tail := args[5:]; len(tail) != 0; {
		var size int
		switch op := tail[0]; {
		case op == 0xa3 && len(tail) >= 5:
			if !writablePEDataContains(f, uint64(binary.LittleEndian.Uint32(tail[1:5])), 4) {
				return errors.New("window callback setup writes outside writable PE data")
			}
			tail = tail[5:]
			continue
		case op >= 0x50 && op <= 0x57:
			size = 1
		case op == 0x6a:
			size = 2
		case op == 0x68:
			size = 5
		}
		if size == 0 || size > len(tail) {
			return errors.New("expected PUSH arguments or an absolute data store before the window callback setter")
		}
		tail = tail[size:]
		slot++
	}
	if slot < firstSlot || slot > lastSlot {
		return fmt.Errorf("argument at stack position %d is outside the window callback slots", slot+1)
	}
	return nil
}

// verifyCallbackTable reads registered PE32 callback pointers from named
// entries or fixed rows selected by an index. Either can contain null callbacks.
func verifyCallbackTable(f *pe.File, data []byte, rec codeRecord, functionStarts, callbackStarts map[uint64]struct{}) error {
	stride, callbackOffsets := int(rec.CallbackTableStride), rec.CallbackTableOffsets
	if len(callbackOffsets) == 0 {
		callbackOffsets = []uint32{4}
		if rec.CallbackTableIndexed {
			callbackOffsets[0] = 0
		}
	}
	end := len(data)
	if !rec.CallbackTableIndexed {
		end -= stride
		terminator := data[end:]
		if rec.CallbackTableNameTerminated {
			if binary.LittleEndian.Uint32(terminator) != 0 {
				return errors.New("callback table is missing its null-name terminator")
			}
			for _, offset := range callbackOffsets {
				if binary.LittleEndian.Uint32(terminator[offset:]) != 0 {
					return fmt.Errorf("callback table terminator contains a callback at offset %d", offset)
				}
			}
		} else {
			for _, value := range terminator {
				if value != 0 {
					return errors.New("callback table is missing its zero terminator")
				}
			}
		}
	}
	for offset := 0; offset < end; offset += stride {
		row := data[offset : offset+stride]
		if !rec.CallbackTableIndexed {
			name := binary.LittleEndian.Uint32(row)
			firstByte, _, err := readDataRange(f, uint64(name), 1)
			if err != nil || firstByte[0] == 0 {
				return fmt.Errorf("callback row %d has invalid name pointer %#08x", offset/stride, name)
			}
		}
		for _, callbackOffset := range callbackOffsets {
			entry := uint64(binary.LittleEndian.Uint32(row[callbackOffset:]))
			if entry == 0 {
				continue
			}
			if _, ok := functionStarts[entry]; !ok {
				return fmt.Errorf("callback row %d at offset %d points to unregistered function start 0x%08X", offset/stride, callbackOffset, entry)
			}
			callbackStarts[entry] = struct{}{}
		}
	}
	return nil
}

func readCodeManifest(name string) (*codeManifest, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var m codeManifest
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("decode code manifest: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("code manifest has trailing JSON data")
		}
		return nil, fmt.Errorf("decode code manifest trailer: %w", err)
	}
	if err := validateCodeManifest(&m); err != nil {
		return nil, fmt.Errorf("invalid code manifest: %w", err)
	}
	return &m, nil
}

func validateCodeManifest(m *codeManifest) error {
	if m.Schema != codeManifestSchema {
		return fmt.Errorf("unsupported schema %q", m.Schema)
	}
	if strings.TrimSpace(m.OracleID) == "" {
		return errors.New("oracle_id must be non-empty")
	}
	if err := validatePath(m.Path); err != nil {
		return err
	}
	if err := validateSHA256(m.FileSHA256, m.Path); err != nil {
		return err
	}
	if m.Format != "PE32/I386" {
		return fmt.Errorf("unsupported executable format %q", m.Format)
	}
	base, err := parseCodeAddress(m.ImageBase)
	if err != nil {
		return fmt.Errorf("invalid image_base: %w", err)
	}
	if base != 0x00400000 {
		return fmt.Errorf("unexpected image_base %s", m.ImageBase)
	}
	if len(m.Functions) == 0 {
		return errors.New("code manifest contains no functions")
	}
	names := make(map[string]bool)
	if err := validateCodeRecords("function", m.Functions, base, names, m.AllowOverlappingRanges); err != nil {
		return err
	}
	if err := validateCodeRecords("data", m.Data, base, names, m.AllowOverlappingRanges); err != nil {
		return err
	}
	return validateJumpContinuations(m, names)
}

func validateJumpContinuations(m *codeManifest, names map[string]bool) error {
	containsCode := func(address uint64) bool {
		for _, record := range m.Data {
			if record.ExecutableSection {
				start, _ := parseCodeAddress(record.Address)
				if start <= address && address < start+uint64(record.Size) {
					return false
				}
			}
		}
		for _, record := range m.Functions {
			start, _ := parseCodeAddress(record.Address)
			if start <= address && address < start+uint64(record.Size) {
				return true
			}
		}
		return false
	}
	targets := make(map[uint64]bool)
	branches := make(map[uint64]bool)
	for _, continuation := range m.JumpContinuations {
		if strings.TrimSpace(continuation.Name) == "" || strings.TrimSpace(continuation.Purpose) == "" || len(continuation.Sites) == 0 {
			return errors.New("jump continuation requires a name, purpose and at least one site")
		}
		if names[continuation.Name] {
			return fmt.Errorf("duplicate jump continuation name %q", continuation.Name)
		}
		names[continuation.Name] = true
		target, err := parseCodeAddress(continuation.Address)
		if err != nil || !containsCode(target) || targets[target] {
			return fmt.Errorf("invalid or duplicate jump continuation address %q", continuation.Address)
		}
		targets[target] = true
		for _, value := range continuation.Sites {
			site, err := parseCodeAddress(value)
			if err != nil || !containsCode(site) || branches[site] || site == target {
				return fmt.Errorf("invalid or duplicate jump continuation site %q", value)
			}
			branches[site] = true
		}
	}
	return nil
}

func validateCodeRecords(kind string, records []codeRecord, base uint64, names map[string]bool, allowOverlaps bool) error {
	var previousEnd uint64
	for i, rec := range records {
		if rec.ExecutableSection && kind != "data" {
			return fmt.Errorf("executable_section is only valid for data records: %q", rec.Name)
		}
		if strings.TrimSpace(rec.Name) == "" || strings.TrimSpace(rec.Purpose) == "" {
			return fmt.Errorf("%s %d has an empty name or purpose", kind, i)
		}
		if names[rec.Name] {
			return fmt.Errorf("duplicate %s name %q", kind, rec.Name)
		}
		names[rec.Name] = true
		for _, evidence := range rec.Evidence {
			if strings.TrimSpace(evidence.Name) == "" || strings.TrimSpace(evidence.Purpose) == "" {
				return fmt.Errorf("%s %q has evidence with an empty name or purpose", kind, rec.Name)
			}
			if names[evidence.Name] {
				return fmt.Errorf("duplicate evidence name %q on %s %q", evidence.Name, kind, rec.Name)
			}
			names[evidence.Name] = true
		}
		va, err := parseCodeAddress(rec.Address)
		if err != nil {
			return fmt.Errorf("invalid address for %q: %w", rec.Name, err)
		}
		if va < base || rec.Size == 0 || rec.Size > 1<<20 {
			return fmt.Errorf("invalid range for %q", rec.Name)
		}
		end := va + uint64(rec.Size)
		if end < va {
			return fmt.Errorf("%s range overflow for %q", kind, rec.Name)
		}
		for _, branch := range [...]struct{ value, field, label string }{
			{rec.DirectCallSite, "direct_call_site", "direct call site"},
			{rec.TailJumpSite, "tail_jump_site", "tail jump site"},
		} {
			if branch.value == "" {
				continue
			}
			if kind != "function" {
				return fmt.Errorf("%s is only valid for function records: %q", branch.field, rec.Name)
			}
			site, err := parseCodeAddress(branch.value)
			if err != nil {
				return fmt.Errorf("invalid %s for %q: %w", branch.label, rec.Name, err)
			}
			if site < base {
				return fmt.Errorf("%s for %q precedes image base", branch.label, rec.Name)
			}
		}
		if registration := rec.WindowCallbackRegistration; registration != nil {
			if kind != "function" {
				return fmt.Errorf("window_callback_registration is only valid for function records: %q", rec.Name)
			}
			for _, address := range []string{registration.PushSite, registration.CallSite} {
				site, err := parseCodeAddress(address)
				if err != nil {
					return fmt.Errorf("invalid window callback site for %q: %w", rec.Name, err)
				}
				if site < base {
					return fmt.Errorf("window callback site for %q precedes image base", rec.Name)
				}
			}
		}
		if stride := rec.CallbackTableStride; stride != 0 || len(rec.CallbackTableOffsets) != 0 || rec.CallbackTableNameTerminated || rec.CallbackTableIndexed {
			if kind != "data" || rec.ExecutableSection {
				return fmt.Errorf("callback_table_stride is only valid for non-executable data records: %q", rec.Name)
			}
			minStride, minRows, firstOffset := uint32(8), uint32(2), uint32(4)
			if rec.CallbackTableIndexed {
				if rec.CallbackTableNameTerminated {
					return fmt.Errorf("indexed callback table %q cannot have a null-name terminator", rec.Name)
				}
				minStride, minRows, firstOffset = 4, 1, 0
			}
			if stride < minStride || stride%4 != 0 || rec.Size%stride != 0 || rec.Size/stride < minRows {
				return fmt.Errorf("invalid callback table stride %d for %q", stride, rec.Name)
			}
			seenOffsets := make(map[uint32]struct{}, len(rec.CallbackTableOffsets))
			for _, offset := range rec.CallbackTableOffsets {
				if offset < firstOffset || offset%4 != 0 || offset > stride-4 {
					return fmt.Errorf("invalid callback table offset %d for %q", offset, rec.Name)
				}
				if _, ok := seenOffsets[offset]; ok {
					return fmt.Errorf("duplicate callback table offset %d for %q", offset, rec.Name)
				}
				seenOffsets[offset] = struct{}{}
			}
		}
		if !allowOverlaps && i > 0 && va < previousEnd {
			return fmt.Errorf("%s ranges are not sorted and disjoint at %q", kind, rec.Name)
		}
		previousEnd = end
		if err := validateSHA256(rec.SHA256, rec.Name); err != nil {
			return err
		}
	}
	return nil
}

func parseCodeAddress(s string) (uint64, error) {
	if len(s) != 10 || !strings.HasPrefix(s, "0x") {
		return 0, fmt.Errorf("address %q must use canonical 0xXXXXXXXX form", s)
	}
	v, err := strconv.ParseUint(s[2:], 16, 32)
	if err != nil || fmt.Sprintf("0x%08X", v) != s {
		return 0, fmt.Errorf("address %q must use canonical 0xXXXXXXXX form", s)
	}
	return v, nil
}

func validateSHA256(value, subject string) error {
	digest, err := hex.DecodeString(value)
	if err != nil || len(digest) != sha256.Size || strings.ToLower(value) != value {
		return fmt.Errorf("invalid SHA-256 for %q", subject)
	}
	return nil
}

func readCodeRange(f *pe.File, va uint64, size uint32) ([]byte, string, error) {
	return readPERange(f, va, size, true)
}

func readDataRange(f *pe.File, va uint64, size uint32) ([]byte, string, error) {
	return readPERange(f, va, size, false)
}

func writablePEDataContains(f *pe.File, va uint64, size uint64) bool {
	oh, ok := f.OptionalHeader.(*pe.OptionalHeader32)
	if !ok {
		return false
	}
	for _, section := range f.Sections {
		if section.Characteristics&(pe.IMAGE_SCN_MEM_WRITE|pe.IMAGE_SCN_MEM_EXECUTE) != pe.IMAGE_SCN_MEM_WRITE {
			continue
		}
		start := uint64(oh.ImageBase) + uint64(section.VirtualAddress)
		length := uint64(section.VirtualSize)
		if length == 0 {
			length = uint64(section.Size)
		}
		if va >= start && va+size <= start+length {
			return true
		}
	}
	return false
}

func readPERange(f *pe.File, va uint64, size uint32, executable bool) ([]byte, string, error) {
	oh, ok := f.OptionalHeader.(*pe.OptionalHeader32)
	if !ok {
		return nil, "", errors.New("not a PE32 optional header")
	}
	base := uint64(oh.ImageBase)
	if va < base {
		return nil, "", errors.New("address precedes image base")
	}
	rva := va - base
	end := rva + uint64(size)
	if end < rva {
		return nil, "", errors.New("range overflow")
	}
	for _, section := range f.Sections {
		start := uint64(section.VirtualAddress)
		rawEnd := start + uint64(section.Size)
		if rva < start || end > rawEnd {
			continue
		}
		isExecutable := section.Characteristics&pe.IMAGE_SCN_MEM_EXECUTE != 0
		if executable && !isExecutable {
			return nil, section.Name, errors.New("range is not in an executable section")
		}
		if !executable && isExecutable {
			return nil, section.Name, errors.New("data range is in an executable section")
		}
		data := make([]byte, int(size))
		n, err := section.ReadAt(data, int64(rva-start))
		if err != nil || n != len(data) {
			return nil, section.Name, fmt.Errorf("read range: got %d of %d bytes: %w", n, len(data), err)
		}
		return data, section.Name, nil
	}
	return nil, "", errors.New("range is outside file-backed PE sections")
}
