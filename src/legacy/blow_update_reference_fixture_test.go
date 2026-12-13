package legacy

type blowOriginalState53C160 struct {
	Objects    [3][7]uint32 `json:"objects"`
	Directions [3]uint16    `json:"directions"`
}

type blowOriginalInput53C160 struct {
	Name             string `json:"name"`
	Entry            string `json:"entry"`
	Candidates       []int  `json:"candidates"`
	CanInteract      bool   `json:"can_interact"`
	ScanMutation     string `json:"scan_mutation"`
	InteractMutation string `json:"interact_mutation"`
	blowOriginalState53C160
}

type blowOriginalEvent53C160 struct {
	Service   string   `json:"service"`
	Index     int32    `json:"index,omitempty"`
	Candidate int      `json:"candidate,omitempty"`
	Rect      []uint32 `json:"rect_bits32,omitempty"`
	blowOriginalState53C160
}

type blowOriginalFixture53C160 struct {
	OriginalSHA string `json:"original_sha256"`
	Contexts    int    `json:"contexts"`
	Executions  int    `json:"executions"`
	Tables      []struct {
		Address string `json:"address"`
		Hex     string `json:"hex"`
	} `json:"tables"`
	Raw []struct {
		Address string `json:"address"`
		Bits    uint32 `json:"bits"`
	} `json:"raw_table_words"`
	Rows []struct {
		Mode      string                    `json:"mode"`
		Input     blowOriginalInput53C160   `json:"input"`
		Output    blowOriginalState53C160   `json:"output"`
		Events    []blowOriginalEvent53C160 `json:"events"`
		Preserved bool                      `json:"nonoutput_bytes_preserved"`
	} `json:"rows"`
}
