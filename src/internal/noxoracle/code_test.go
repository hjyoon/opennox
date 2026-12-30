package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"strings"
	"testing"
)

func TestValidateCodeManifest(t *testing.T) {
	m := validCodeManifest()
	m.Functions[0].Evidence = []codeRangeEvidence{{Name: "prior_test", Purpose: "Additional execution coverage."}}
	m.Data[0].Evidence = []codeRangeEvidence{{Name: "prior_data", Purpose: "An earlier data lookup."}}
	if err := validateCodeManifest(&m); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		edit func(*codeManifest)
		want string
	}{
		{
			name: "noncanonical address",
			edit: func(m *codeManifest) { m.Functions[0].Address = "0x004e44f0" },
			want: "canonical",
		},
		{
			name: "overlap",
			edit: func(m *codeManifest) { m.Functions[1].Address = "0x004E44F8" },
			want: "sorted and disjoint",
		},
		{
			name: "bad digest",
			edit: func(m *codeManifest) { m.Functions[0].SHA256 = "00" },
			want: "invalid SHA-256",
		},
		{
			name: "data overlap",
			edit: func(m *codeManifest) { m.Data[1].Address = "0x005B5E5C" },
			want: "data ranges are not sorted and disjoint",
		},
		{
			name: "duplicate name",
			edit: func(m *codeManifest) { m.Functions[1].Name = m.Functions[0].Name },
			want: "duplicate function name",
		},
		{
			name: "duplicate name across kinds",
			edit: func(m *codeManifest) { m.Data[0].Name = m.Functions[0].Name },
			want: "duplicate data name",
		},
		{
			name: "empty evidence purpose",
			edit: func(m *codeManifest) {
				m.Functions[0].Evidence = []codeRangeEvidence{{Name: "prior_test"}}
			},
			want: "evidence with an empty name or purpose",
		},
		{
			name: "duplicate evidence and canonical name",
			edit: func(m *codeManifest) {
				m.Functions[0].Evidence = []codeRangeEvidence{{Name: m.Functions[0].Name, Purpose: "Other context."}}
			},
			want: "duplicate evidence name",
		},
		{
			name: "duplicate evidence across kinds",
			edit: func(m *codeManifest) {
				evidence := codeRangeEvidence{Name: "repeated label", Purpose: "Other context."}
				m.Functions[0].Evidence = []codeRangeEvidence{evidence}
				m.Data[0].Evidence = []codeRangeEvidence{evidence}
			},
			want: "duplicate evidence name",
		},
		{
			name: "noncanonical direct call site",
			edit: func(m *codeManifest) { m.Functions[0].DirectCallSite = "0x004e44e0" },
			want: "invalid direct call site",
		},
		{
			name: "direct call on a data record",
			edit: func(m *codeManifest) { m.Data[0].DirectCallSite = "0x004E44E0" },
			want: "only valid for function records",
		},
		{
			name: "noncanonical tail jump site",
			edit: func(m *codeManifest) { m.Functions[0].TailJumpSite = "0x004e44e0" },
			want: "invalid tail jump site",
		},
		{
			name: "tail jump on a data record",
			edit: func(m *codeManifest) { m.Data[0].TailJumpSite = "0x004E44E0" },
			want: "tail_jump_site is only valid for function records",
		},
		{
			name: "window callback on a data record",
			edit: func(m *codeManifest) {
				m.Data[0].WindowCallbackRegistration = &windowCallbackRegistration{"0x004E44E0", "0x004E44E6"}
			},
			want: "window_callback_registration is only valid for function records",
		},
		{
			name: "missing window callback push site",
			edit: func(m *codeManifest) {
				m.Functions[0].WindowCallbackRegistration = &windowCallbackRegistration{CallSite: "0x004E44E6"}
			},
			want: "invalid window callback site",
		},
		{
			name: "callback table with a partial row",
			edit: func(m *codeManifest) { m.Data[0].CallbackTableStride = 12 },
			want: "invalid callback table stride",
		},
		{
			name: "callback terminator mode without a stride",
			edit: func(m *codeManifest) { m.Data[0].CallbackTableNameTerminated = true },
			want: "invalid callback table stride",
		},
		{
			name: "callback table in executable section",
			edit: func(m *codeManifest) {
				m.Data[0].CallbackTableStride = 8
				m.Data[0].ExecutableSection = true
			},
			want: "only valid for non-executable data",
		},
		{
			name: "callback offset outside row",
			edit: func(m *codeManifest) {
				m.Data[0].CallbackTableStride = 8
				m.Data[0].CallbackTableOffsets = []uint32{4, 8}
			},
			want: "invalid callback table offset 8",
		},
		{
			name: "callback offset overlaps name pointer",
			edit: func(m *codeManifest) {
				m.Data[0].CallbackTableStride = 8
				m.Data[0].CallbackTableOffsets = []uint32{0}
			},
			want: "invalid callback table offset 0",
		},
		{
			name: "indexed callback table with a named terminator",
			edit: func(m *codeManifest) {
				m.Data[0].CallbackTableStride = 8
				m.Data[0].CallbackTableIndexed = true
				m.Data[0].CallbackTableNameTerminated = true
			},
			want: "cannot have a null-name terminator",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := validCodeManifest()
			tc.edit(&m)
			if err := validateCodeManifest(&m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("validateCodeManifest() = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestExecutableDataSectionClassificationIsExplicitAndDataOnly(t *testing.T) {
	m := validCodeManifest()
	if m.Data[0].ExecutableSection {
		t.Fatal("default data classification must remain non-executable")
	}
	m.Data[0].ExecutableSection = true
	if err := validateCodeManifest(&m); err != nil {
		t.Fatal("explicit data section classification", err)
	}
	m.Functions[0].ExecutableSection = true
	if err := validateCodeManifest(&m); err == nil || !strings.Contains(err.Error(), "only valid for data records") {
		t.Fatalf("function section override = %v, want rejection", err)
	}
}

func TestReadCodeRange(t *testing.T) {
	code := []byte{0x90, 0x8b, 0x44, 0x24, 0x04, 0xc3}
	data := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}
	f := &pe.File{
		FileHeader:     pe.FileHeader{Machine: pe.IMAGE_FILE_MACHINE_I386},
		OptionalHeader: &pe.OptionalHeader32{Magic: 0x10b, ImageBase: 0x00400000},
		Sections: []*pe.Section{
			{
				SectionHeader: pe.SectionHeader{
					Name:            ".text",
					VirtualAddress:  0x1000,
					VirtualSize:     uint32(len(code)),
					Size:            uint32(len(code)),
					Characteristics: pe.IMAGE_SCN_MEM_EXECUTE,
				},
				ReaderAt: bytes.NewReader(code),
			},
			{
				SectionHeader: pe.SectionHeader{
					Name:           ".data",
					VirtualAddress: 0x2000,
					VirtualSize:    uint32(len(data)),
					Size:           uint32(len(data)),
				},
				ReaderAt: bytes.NewReader(data),
			},
		},
	}
	got, section, err := readCodeRange(f, 0x00401001, 4)
	if err != nil {
		t.Fatal(err)
	}
	if section != ".text" || !bytes.Equal(got, code[1:5]) {
		t.Fatalf("readCodeRange() = %x in %q", got, section)
	}
	if _, _, err := readCodeRange(f, 0x00401004, 4); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("out-of-range read error = %v", err)
	}
	if _, _, err := readCodeRange(f, 0x00402001, 1); err == nil || !strings.Contains(err.Error(), "not in an executable") {
		t.Fatalf("non-executable read error = %v", err)
	}
	got, section, err = readDataRange(f, 0x00402001, 4)
	if err != nil {
		t.Fatal(err)
	}
	if section != ".data" || !bytes.Equal(got, data[1:5]) {
		t.Fatalf("readDataRange() = %x in %q", got, section)
	}
	if _, _, err := readDataRange(f, 0x00401001, 1); err == nil || !strings.Contains(err.Error(), "data range is in an executable") {
		t.Fatalf("executable data read error = %v", err)
	}
}

func TestVerifyContinuationJump(t *testing.T) {
	code := []byte{
		0xeb, 4, 0xeb, 0, 0x90, 0x90, 0xc3, 0x90,
		0xe9, 0xf9, 0xff, 0xff, 0xff,
		0xe8, 0xf4, 0xff, 0xff, 0xff,
	}
	f := &pe.File{
		OptionalHeader: &pe.OptionalHeader32{Magic: 0x10b, ImageBase: 0x00400000},
		Sections: []*pe.Section{{
			SectionHeader: pe.SectionHeader{
				Name:            ".text",
				VirtualAddress:  0x1000,
				VirtualSize:     uint32(len(code)),
				Size:            uint32(len(code)),
				Characteristics: pe.IMAGE_SCN_MEM_EXECUTE,
			},
			ReaderAt: bytes.NewReader(code),
		}},
	}
	for _, site := range []uint64{0x00401000, 0x00401008} {
		if err := verifyContinuationJump(f, site, 0x00401006); err != nil {
			t.Fatalf("continuation at 0x%08X: %v", site, err)
		}
	}
	if err := verifyContinuationJump(f, 0x00401000, 0x00401007); err == nil {
		t.Fatal("accepted a short jump to the wrong target")
	}
	if err := verifyContinuationJump(f, 0x00401002, 0x00401004); err == nil {
		t.Fatal("accepted a jump to its following instruction")
	}
	if err := verifyContinuationJump(f, 0x0040100D, 0x00401006); err == nil {
		t.Fatal("accepted a call as a jump continuation")
	}
}

func TestValidateJumpContinuationAddresses(t *testing.T) {
	m := validCodeManifest()
	m.JumpContinuations = []jumpContinuation{{
		Name:    "shared_return_4E44F4",
		Address: "0x004E44F4",
		Sites:   []string{"0x004E44F0"},
		Purpose: "Shares the original return path.",
	}}
	if err := validateCodeManifest(&m); err != nil {
		t.Fatal(err)
	}
	m.JumpContinuations[0].Sites = append(m.JumpContinuations[0].Sites, "0x004E44F0")
	if err := validateCodeManifest(&m); err == nil {
		t.Fatal("accepted a duplicate jump site")
	}
	m.JumpContinuations[0].Sites = []string{m.Data[0].Address}
	if err := validateCodeManifest(&m); err == nil {
		t.Fatal("accepted a jump site outside original code")
	}
}

func TestVerifyCallbackTableRequiresExactFunctionStarts(t *testing.T) {
	const (
		label = 0x00402000
		entry = 0x00401000
	)
	f := &pe.File{
		OptionalHeader: &pe.OptionalHeader32{ImageBase: 0x00400000},
		Sections: []*pe.Section{{
			SectionHeader: pe.SectionHeader{Name: ".data", VirtualAddress: 0x2000, Size: 2},
			ReaderAt:      bytes.NewReader([]byte{'A', 0}),
		}},
	}
	const stride = 16
	table := make([]byte, 4*stride)
	for i := 0; i < 3; i++ {
		binary.LittleEndian.PutUint32(table[i*stride:], label)
	}
	binary.LittleEndian.PutUint32(table[4:], entry)
	binary.LittleEndian.PutUint32(table[stride+4:], entry)
	starts := map[uint64]struct{}{entry: {}}
	targets := make(map[uint64]struct{})
	verifyNamed := func(data []byte, offsets []uint32, nameTerminated bool) error {
		rec := codeRecord{
			CallbackTableStride: stride, CallbackTableOffsets: offsets, CallbackTableNameTerminated: nameTerminated,
		}
		return verifyCallbackTable(f, data, rec, starts, targets)
	}
	if err := verifyNamed(table, nil, false); err != nil {
		t.Fatal(err)
	}
	if _, ok := targets[entry]; !ok || len(targets) != 1 {
		t.Fatalf("callback aliases and null target resolved to %v", targets)
	}
	t.Run("null name with help metadata", func(t *testing.T) {
		named := bytes.Clone(table)
		terminator := named[len(named)-stride:]
		binary.LittleEndian.PutUint32(terminator[8:], label)
		if err := verifyNamed(named, nil, false); err == nil {
			t.Fatal("accepted metadata in an all-zero terminator")
		}
		if err := verifyNamed(named, nil, true); err != nil {
			t.Fatal(err)
		}
		binary.LittleEndian.PutUint32(terminator[4:], entry)
		if err := verifyNamed(named, nil, true); err == nil || !strings.Contains(err.Error(), "contains a callback") {
			t.Fatalf("callback in terminator: %v", err)
		}
		binary.LittleEndian.PutUint32(terminator[4:], 0)
		binary.LittleEndian.PutUint32(terminator, label)
		if err := verifyNamed(named, nil, true); err == nil || !strings.Contains(err.Error(), "null-name terminator") {
			t.Fatalf("name in terminator: %v", err)
		}
	})
	binary.LittleEndian.PutUint32(table[12:], entry+2)
	if err := verifyNamed(table, []uint32{4, 12}, false); err == nil || !strings.Contains(err.Error(), "offset 12 points to unregistered function start 0x00401002") {
		t.Fatalf("auxiliary callback target = %v, want unregistered start", err)
	}
	starts[entry+2] = struct{}{}
	if err := verifyNamed(table, []uint32{4, 12}, false); err != nil {
		t.Fatal(err)
	}
	if _, ok := targets[entry+2]; !ok || len(targets) != 2 {
		t.Fatalf("auxiliary callback resolved to %v", targets)
	}
	binary.LittleEndian.PutUint32(table[4:], entry+1)
	if err := verifyNamed(table, nil, false); err == nil || !strings.Contains(err.Error(), "unregistered function start 0x00401001") {
		t.Fatalf("interior callback target = %v, want unregistered start", err)
	}
	table[len(table)-1] = 1
	if err := verifyNamed(table, nil, false); err == nil || !strings.Contains(err.Error(), "zero terminator") {
		t.Fatalf("callback terminator = %v, want invalid terminator", err)
	}
}

func TestVerifyIndexedCallbackTableIncludesTheLastRow(t *testing.T) {
	const enter, leave = 0x00401000, 0x00401010
	rec := codeRecord{CallbackTableStride: 8, CallbackTableOffsets: []uint32{0, 4}, CallbackTableIndexed: true}
	table := make([]byte, 24)
	binary.LittleEndian.PutUint32(table[8:], leave)
	binary.LittleEndian.PutUint32(table[20:], enter)
	starts := map[uint64]struct{}{leave: {}}
	if err := verifyCallbackTable(nil, table, rec, starts, make(map[uint64]struct{})); err == nil ||
		!strings.Contains(err.Error(), "row 2 at offset 4 points to unregistered function start 0x00401000") {
		t.Fatalf("final indexed row = %v", err)
	}
	starts[enter] = struct{}{}
	targets := make(map[uint64]struct{})
	if err := verifyCallbackTable(nil, table, rec, starts, targets); err != nil {
		t.Fatal(err)
	}
	_, foundEnter := targets[enter]
	_, foundLeave := targets[leave]
	if !foundEnter || !foundLeave || len(targets) != 2 {
		t.Fatalf("indexed callbacks resolved to %v", targets)
	}
}

func TestVerifyDirectBranchRequiresDeclaredTarget(t *testing.T) {
	const base = 0x00401000
	code := []byte{
		0xe8, 10, 0, 0, 0, // 00401000 -> 0040100F
		0xe8, 0xf6, 0xff, 0xff, 0xff, // 00401005 -> 00401000
		0xe8, 0, 0, 0, 0, // 0040100A -> 0040100F (following instruction)
		0x90, 0, 0, 0, 0,
		0xe9, 0xe7, 0xff, 0xff, 0xff, // 00401014 -> 00401000
		0xe9, 5, 0, 0, 0, // 00401019 -> 00401023
		0xe9, 0, 0, 0, 0, // 0040101E -> 00401023 (following instruction)
		0xc3,
	}
	f := &pe.File{
		OptionalHeader: &pe.OptionalHeader32{ImageBase: 0x00400000},
		Sections: []*pe.Section{{
			SectionHeader: pe.SectionHeader{
				Name: ".text", VirtualAddress: 0x1000, Size: uint32(len(code)), Characteristics: pe.IMAGE_SCN_MEM_EXECUTE,
			},
			ReaderAt: bytes.NewReader(code),
		}},
	}
	for _, tc := range []struct {
		site, entry uint64
		opcode      byte
		mnemonic    string
		want        string
	}{
		{base, base + 15, 0xe8, "CALL", ""},
		{base + 5, base, 0xe8, "CALL", ""},
		{base + 20, base, 0xe9, "JMP", ""},
		{base + 25, base + 35, 0xe9, "JMP", ""},
		{base, base + 16, 0xe8, "CALL", "direct CALL targets 0x0040100F, want 0x00401010"},
		{base + 10, base + 15, 0xe8, "CALL", "targets its following instruction"},
		{base + 15, base, 0xe8, "CALL", "direct CALL rel32 opcode"},
		{base + 20, base + 1, 0xe9, "JMP", "direct JMP targets 0x00401000, want 0x00401001"},
		{base, base + 15, 0xe9, "JMP", "direct JMP rel32 opcode"},
		{base + 30, base + 35, 0xe9, "JMP", "targets its following instruction"},
	} {
		err := verifyDirectBranch(f, tc.site, tc.entry, tc.opcode, tc.mnemonic)
		if tc.want == "" {
			if err != nil {
				t.Errorf("%s %#x -> %#x: %v", tc.mnemonic, tc.site, tc.entry, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s %#x -> %#x: %v, want %q", tc.mnemonic, tc.site, tc.entry, err, tc.want)
		}
	}
}

func TestVerifyWindowCallbackRegistration(t *testing.T) {
	const (
		base     = 0x00401000
		entry    = 0x00402000
		single   = 0x0046B300
		triple   = 0x0046B430
		loader   = 0x004A0AD0
		quickbar = 0x004601F0
	)
	pointer := []byte{0x68, 0, 0x20, 0x40, 0}
	tests := []struct {
		name   string
		args   []byte
		setter uint32
		want   string
	}{
		{"single slot", []byte{0x50}, single, ""},
		{"two other callbacks and the window", []byte{0x6a, 0, 0x68, 0x10, 0x20, 0x40, 0, 0x50}, triple, ""},
		{"window definition callback", []byte{0x50}, loader, ""},
		{"absolute store to the zero-filled window slot", []byte{0x50, 0xa3, 0x80, 0x30, 0x40, 0}, triple, ""},
		{"absolute store to code", []byte{0x50, 0xa3, 0, 0x10, 0x40, 0}, triple, "writes outside writable PE data"},
		{"quickbar event callback", []byte{0x50, 0x51, 0x52, 0x53, 0x56}, quickbar, ""},
		{"quickbar draw callback", []byte{0x68, 0x10, 0x20, 0x40, 0, 0x50, 0x51, 0x52, 0x53, 0x56}, quickbar, ""},
		{"quickbar spacing is not a callback", []byte{0x50, 0x51, 0x52, 0x53}, quickbar, "outside the window callback slots"},
		{"window pointer slot", nil, single, "invalid window callback argument span"},
		{"extra argument", []byte{0x51, 0x50}, single, "outside the window callback slots"},
		{"not a callback setter", []byte{0x50}, 0x0046B010, "outside the original window callback setters"},
		{"interrupted push sequence", []byte{0x90, 0x50}, single, "expected PUSH arguments"},
		{"truncated argument", []byte{0x6a}, single, "expected PUSH arguments"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			code := append(bytes.Clone(pointer), test.args...)
			call := uint32(base + len(code))
			code = append(code, 0xe8, 0, 0, 0, 0)
			binary.LittleEndian.PutUint32(code[len(code)-4:], test.setter-(call+5))
			f := &pe.File{
				OptionalHeader: &pe.OptionalHeader32{ImageBase: 0x00400000},
				Sections: []*pe.Section{{
					SectionHeader: pe.SectionHeader{
						Name: ".text", VirtualAddress: 0x1000, Size: uint32(len(code)),
						Characteristics: pe.IMAGE_SCN_MEM_EXECUTE,
					},
					ReaderAt: bytes.NewReader(code),
				}, {
					SectionHeader: pe.SectionHeader{
						Name: ".data", VirtualAddress: 0x3000, VirtualSize: 0x100, Size: 4,
						Characteristics: pe.IMAGE_SCN_MEM_WRITE,
					},
					ReaderAt: bytes.NewReader(make([]byte, 4)),
				}},
			}
			err := verifyWindowCallbackRegistration(f, base, uint64(call), entry)
			if test.want != "" {
				if err == nil || !strings.Contains(err.Error(), test.want) {
					t.Fatalf("window callback registration = %v, want %q", err, test.want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := verifyWindowCallbackRegistration(f, base, uint64(call), entry+1); err == nil ||
				!strings.Contains(err.Error(), "window callback PUSH targets 0x00402000, want 0x00402001") {
				t.Fatalf("misdirected window callback pointer = %v", err)
			}
		})
	}
}

func validCodeManifest() codeManifest {
	return codeManifest{
		Schema:     codeManifestSchema,
		OracleID:   "test-copy",
		Path:       "GAME.EXE",
		FileSHA256: strings.Repeat("0", 64),
		Format:     "PE32/I386",
		ImageBase:  "0x00400000",
		Functions: []codeRecord{
			{Name: "first", Address: "0x004E44F0", Size: 15, SHA256: strings.Repeat("1", 64), Purpose: "first test"},
			{Name: "second", Address: "0x004E4500", Size: 94, SHA256: strings.Repeat("2", 64), Purpose: "second test"},
		},
		Data: []codeRecord{
			{Name: "first_data", Address: "0x005B5E58", Size: 16, SHA256: strings.Repeat("3", 64), Purpose: "first data test"},
			{Name: "second_data", Address: "0x005B5E68", Size: 16, SHA256: strings.Repeat("4", 64), Purpose: "second data test"},
		},
	}
}

func TestValidateCodeManifestOverlappingAliasesRequireOptIn(t *testing.T) {
	m := validCodeManifest()
	alias := m.Functions[0]
	alias.Name, alias.Size, alias.Purpose = "function_prefix_alias", 2, "retained prefix seal"
	m.Functions = append(m.Functions, alias)
	dataAlias := m.Data[0]
	dataAlias.Name, dataAlias.Size, dataAlias.Purpose = "data_prefix_alias", 2, "retained data prefix seal"
	m.Data = append(m.Data, dataAlias)
	if err := validateCodeManifest(&m); err == nil || !strings.Contains(err.Error(), "sorted and disjoint") {
		t.Fatalf("default validation = %v, want strict order/overlap rejection", err)
	}
	m.AllowOverlappingRanges = true
	if err := validateCodeManifest(&m); err != nil {
		t.Fatalf("explicit overlapping alias policy = %v", err)
	}
}

func TestValidateCodeManifestAliasPolicyRetainsRecordChecks(t *testing.T) {
	cases := []struct {
		name, want string
		edit       func(*codeManifest)
	}{
		{"duplicate name", "duplicate function name", func(m *codeManifest) { m.Functions[1].Name = m.Functions[0].Name }},
		{"cross-kind duplicate", "duplicate data name", func(m *codeManifest) { m.Data[0].Name = m.Functions[0].Name }},
		{"bad digest", "invalid SHA-256", func(m *codeManifest) { m.Functions[0].SHA256 = "00" }},
		{"zero size", "invalid range", func(m *codeManifest) { m.Functions[0].Size = 0 }},
		{"noncanonical address", "canonical", func(m *codeManifest) { m.Functions[0].Address = "0x004e44f0" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := validCodeManifest()
			m.AllowOverlappingRanges = true
			tc.edit(&m)
			if err := validateCodeManifest(&m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("alias policy validation = %v, want %q", err, tc.want)
			}
		})
	}
}
